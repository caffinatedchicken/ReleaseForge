// forge is BAWK Release Forge's main window: pick a release candidate, see
// everything Forge checked, approve, and have forge-sign sign it. forge.exe
// itself never reads a private key, never runs a candidate and has no
// network code.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/caffinatedchicken/ReleaseForge/internal/release"
	"github.com/caffinatedchicken/ReleaseForge/internal/state"
	"github.com/caffinatedchicken/ReleaseForge/internal/third_party/minisign"
	"github.com/caffinatedchicken/ReleaseForge/internal/version"
	ui "github.com/caffinatedchicken/ReleaseForge/internal/winui"
)

const (
	idCand = 10 + iota
	idCandPick
	idCheck
	idMemo
	idKey
	idKeyPick
	idTestKey
	idApprove
	idSign
	idVerify
)

var (
	wnd                                  ui.HWND
	lblCand, cand, candPick, check, memo ui.HWND
	lblKey, key, keyPick, testKey        ui.HWND
	approve, signBtn, verifyBtn, status  ui.HWND
	st                                   *state.State
	stDir                                string
	review                               *release.Review
)

func main() {
	runtime.LockOSThread()
	ui.Init()
	stDir = state.Dir()
	var err error
	st, err = state.Load(stDir)
	wnd = ui.NewWindow("BAWKReleaseForge", "BAWK Release Forge "+version.Version, 920, 660, false, proc)
	if err != nil {
		setStatus(tr("stateBroken") + err.Error())
	}
	ui.Show(wnd)
	ui.Run(wnd)
}

func proc(h ui.HWND, msg uint32, wp, lp uintptr) (uintptr, bool) {
	switch msg {
	case ui.WmCreate:
		lblCand = ui.Label(h, tr("candidate"))
		cand = ui.Edit(h, idCand)
		candPick = ui.Button(h, tr("pick"), idCandPick)
		check = ui.Button(h, tr("check"), idCheck)
		memo = ui.Memo(h, idMemo)
		lblKey = ui.Label(h, tr("keyFile"))
		key = ui.Edit(h, idKey)
		keyPick = ui.Button(h, tr("pick"), idKeyPick)
		testKey = ui.Button(h, tr("testKey"), idTestKey)
		approve = ui.Check(h, tr("approve"), idApprove)
		signBtn = ui.Button(h, tr("sign"), idSign)
		verifyBtn = ui.Button(h, tr("verify"), idVerify)
		status = ui.Label(h, "")
		ui.SetText(cand, st.Candidate)
		ui.SetText(key, st.KeyPath)
		ui.SetText(memo, tr("intro"))
		ui.Enable(signBtn, false)
		return 0, false
	case ui.WmSize:
		layout(int(lp&0xFFFF), int(lp>>16&0xFFFF))
		return 0, true
	case ui.WmCommand:
		if wp>>16 != ui.BnClicked {
			if int(wp&0xFFFF) == idCand && wp>>16 == 0x0300 { // EN_CHANGE: a new path invalidates the review
				invalidate()
			}
			return 0, false
		}
		switch int(wp & 0xFFFF) {
		case idCandPick:
			if p, ok := ui.PickFolder(h, tr("pickCand")); ok {
				ui.SetText(cand, p)
				doCheck()
			}
		case idCheck, ui.IDOK:
			doCheck()
		case idKeyPick:
			if p, ok := ui.PickFile(h, tr("pickKey"), "minisign key (*.key)", "*.key", "*", "*.*"); ok {
				ui.SetText(key, p)
				keyInfo()
			}
		case idTestKey:
			makeTestKey()
		case idApprove:
			updateSign()
		case idSign:
			doSign()
		case idVerify:
			doVerify()
		}
		return 0, true
	case wmSignerDone:
		ui.Enable(wnd, true)
		ui.Focus(memo)
		if d := signerDone; d != nil {
			signerDone = nil
			d(signerResult.code, signerResult.err)
		}
		return 0, true
	case ui.WmClose:
		if signerDone != nil { // never leave a running signer behind
			return 0, true
		}
		ui.Close(h)
		return 0, true
	case ui.WmDestroy:
		ui.Quit()
		return 0, true
	}
	return 0, false
}

func layout(w, h int) {
	p, rh, bw := ui.S(10), ui.S(26), ui.S(110)
	lw := ui.S(120)
	y := p
	ui.Move(lblCand, p, y+ui.S(4), lw, rh)
	ui.Move(cand, p+lw, y, w-2*p-lw-2*bw-ui.S(10), rh)
	ui.Move(candPick, w-p-2*bw-ui.S(5), y, bw, rh)
	ui.Move(check, w-p-bw, y, bw, rh)
	y += rh + p
	memoH := h - y - 3*rh - 4*p - ui.S(20)
	ui.Move(memo, p, y, w-2*p, memoH)
	y += memoH + p
	ui.Move(lblKey, p, y+ui.S(4), lw, rh)
	ui.Move(key, p+lw, y, w-2*p-lw-bw-ui.S(160)-ui.S(10), rh)
	ui.Move(keyPick, w-p-bw-ui.S(160)-ui.S(5), y, bw, rh)
	ui.Move(testKey, w-p-ui.S(160), y, ui.S(160), rh)
	y += rh + p
	ui.Move(approve, p, y, w-2*p-2*bw-ui.S(40), rh)
	ui.Move(signBtn, w-p-2*bw-ui.S(5), y, bw, rh)
	ui.Move(verifyBtn, w-p-bw, y, bw, rh)
	y += rh + p
	ui.Move(status, p, y, w-2*p, ui.S(20))
}

func setStatus(s string) { ui.SetText(status, s) }

func invalidate() {
	review = nil
	updateSign()
}

func updateSign() {
	ok := review != nil && review.CanSign() && ui.Checked(approve) && strings.TrimSpace(ui.Text(key)) != ""
	ui.Enable(signBtn, ok)
}

// ---- review ----

func doCheck() {
	dir := strings.TrimSpace(ui.Text(cand))
	if dir == "" {
		setStatus(tr("noCand"))
		return
	}
	review = release.Inspect(dir, st.Last)
	st.Candidate = dir
	saveState()
	ui.SetText(memo, report(review))
	if review.CanSign() {
		setStatus(tr("reviewOK"))
	} else {
		setStatus(tr("reviewBad"))
	}
	updateSign()
}

func tag(s release.Severity) string {
	switch s {
	case release.OK:
		return "[OK]     "
	case release.Info:
		return "[INFO]   "
	case release.Warn:
		return tr("tagWarn")
	}
	return tr("tagErr")
}

func report(r *release.Review) string {
	var b strings.Builder
	line := func(f string, a ...any) { fmt.Fprintf(&b, f+"\r\n", a...) }
	line("%s %s", tr("candFolder"), r.Dir)
	if c := r.Candidate; c != nil {
		line("")
		line("%s", tr("reported"))
		line("  App: %s   Version: %s   Seq: %d", c.App, c.Version, c.Seq)
		line("  Commit: %s   Build: %s   Tests: %s", dash(c.Commit), dash(c.Build), dash(c.Tests))
	}
	if len(r.Files) > 0 {
		line("")
		line("%s", tr("measured"))
		files := append([]release.FileEntry(nil), r.Files...)
		sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
		for _, f := range files {
			line("  %s  (%s)", f.Name, size(f.Size))
			line("    SHA-256 %s", f.SHA256)
		}
	}
	line("")
	line("%s", tr("checks"))
	for _, f := range r.Findings {
		line("  %s%s", tag(f.Sev), f.Text)
	}
	line("")
	if r.CanSign() {
		line("%s", tr("canSign"))
	} else {
		line("%s", tr("cannotSign"))
	}
	return b.String()
}

func dash(s string) string {
	if s == "" {
		return "–"
	}
	return s
}

func size(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

// ---- keys ----

func pubFor(keyPath string) string {
	return strings.TrimSuffix(keyPath, filepath.Ext(keyPath)) + ".pub"
}

// keyWarnings flags risky key locations: inside a git repository or a
// folder that is probably synchronised.
func keyWarnings(p string) []string {
	var w []string
	low := strings.ToLower(p)
	for _, s := range []string{"onedrive", "dropbox", "google drive", "filen", "proton drive"} {
		if strings.Contains(low, s) {
			w = append(w, tr("syncWarn"))
			break
		}
	}
	for d := filepath.Dir(p); ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			w = append(w, tr("gitWarn"))
			break
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	return w
}

func keyInfo() {
	k := strings.TrimSpace(ui.Text(key))
	pub, _, err := release.ReadPublicKey(pubFor(k))
	if err != nil {
		setStatus(tr("noPub") + pubFor(k))
		return
	}
	id := release.KeyIDString(pub.ID())
	msg := fmt.Sprintf(tr("keyIs"), id)
	if st.IsTestKey(id) || strings.HasPrefix(filepath.Base(k), "bawk-TEST-") {
		msg += " – " + tr("isTest")
	}
	for _, w := range keyWarnings(k) {
		msg += " ⚠ " + w
	}
	st.KeyPath = k
	saveState()
	setStatus(msg)
	updateSign()
}

func signerExe() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	p := filepath.Join(filepath.Dir(exe), "forge-sign.exe")
	if _, err := os.Stat(p); err != nil {
		return "", errors.New(tr("noSigner"))
	}
	return p, nil
}

var signerDone func(code int, err error)
var signerResult struct {
	code int
	err  error
}

// runSigner starts forge-sign without freezing this window; done runs on
// the window's thread when the signer has exited.
func runSigner(done func(code int, err error), args ...string) {
	exe, err := signerExe()
	if err != nil {
		done(1, err)
		return
	}
	ui.Enable(wnd, false)
	signerDone = done
	go func() {
		err := exec.Command(exe, args...).Run()
		code := 0
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code, err = ee.ExitCode(), nil
		} else if err != nil {
			code = 1
		}
		signerResult.code, signerResult.err = code, err
		ui.Post(wnd, wmSignerDone, 0, 0)
	}()
}

const wmSignerDone = ui.WmApp + 1

func makeTestKey() {
	dir, ok := ui.PickFolder(wnd, tr("pickTestDir"))
	if !ok {
		return
	}
	before, _ := filepath.Glob(filepath.Join(dir, "bawk-TEST-*.key"))
	runSigner(func(code int, err error) {
		if err != nil || code != 0 {
			if err != nil {
				ui.Warn(wnd, "Release Forge", err.Error())
			}
			return
		}
		testKeyCreated(dir, before)
	}, "-newtestkey", dir)
}

func testKeyCreated(dir string, before []string) {
	after, _ := filepath.Glob(filepath.Join(dir, "bawk-TEST-*.key"))
	seen := map[string]bool{}
	for _, b := range before {
		seen[b] = true
	}
	for _, a := range after {
		if seen[a] {
			continue
		}
		if pub, _, err := release.ReadPublicKey(pubFor(a)); err == nil {
			st.AddTestKey(release.KeyIDString(pub.ID()))
		}
		ui.SetText(key, a)
	}
	keyInfo()
}

// ---- sign ----

func doSign() {
	dir := strings.TrimSpace(ui.Text(cand))
	k := strings.TrimSpace(ui.Text(key))
	// re-check right before signing: nothing may have changed since the review
	fresh := release.Inspect(dir, st.Last)
	if review == nil || !fresh.CanSign() || report(fresh) != report(review) {
		review = fresh
		ui.SetText(memo, report(fresh))
		ui.Warn(wnd, "Release Forge", tr("changed"))
		updateSign()
		return
	}
	pub, pubText, err := release.ReadPublicKey(pubFor(k))
	if err != nil {
		ui.Warn(wnd, "Release Forge", tr("noPub")+pubFor(k))
		return
	}
	id := release.KeyIDString(pub.ID())
	test := st.IsTestKey(id) || strings.HasPrefix(filepath.Base(k), "bawk-TEST-")
	if w := keyWarnings(k); len(w) > 0 && !test {
		if !ui.Ask(wnd, "Release Forge", strings.Join(w, "\n")+"\n\n"+tr("signAnyway")) {
			return
		}
	}
	m, err := release.NewManifest(fresh, id, test)
	if err != nil {
		ui.Warn(wnd, "Release Forge", err.Error())
		return
	}
	mb := m.Bytes()
	out := filepath.Join(dir, release.ExportDir)
	if err := os.MkdirAll(out, 0o755); err != nil {
		ui.Warn(wnd, "Release Forge", err.Error())
		return
	}
	mPath, sPath := filepath.Join(out, release.ManifestFile), filepath.Join(out, release.SignatureFile)
	if err := release.WriteNew(mPath, mb); err != nil {
		ui.Warn(wnd, "Release Forge", fmt.Sprintf(tr("exists"), out))
		return
	}
	runSigner(func(code int, err error) {
		signed(code, err, dir, out, mPath, mb, m, pub, pubText, test)
	}, "-manifest", mPath, "-key", k, "-out", sPath)
}

func signed(code int, err error, dir, out, mPath string, mb []byte, m *release.Manifest, pub minisign.PublicKey, pubText string, test bool) {
	if err != nil || code != 0 {
		os.Remove(mPath) // only the manifest this run created; the signature was not written
		os.Remove(out)   // only if empty
		if err != nil {
			ui.Warn(wnd, "Release Forge", err.Error())
		}
		if code == 2 {
			setStatus(tr("cancelled"))
		} else {
			setStatus(tr("signFailed"))
		}
		return
	}
	// prove the result: verify what was written against the public key
	v := release.Verify(out, dir, pub)
	if !v.OK() {
		ui.SetText(memo, verifyReport(v))
		ui.Warn(wnd, "Release Forge", tr("verifyFailedAfter"))
		return
	}
	if note, err := release.Note(mb, pubText); err == nil {
		release.WriteNew(filepath.Join(out, release.NoteFile), note)
	}
	if !test {
		st.Signed(m.App, m.Seq)
	}
	saveState()
	ui.SetText(memo, verifyReport(v)+"\r\n"+fmt.Sprintf(tr("written"), out))
	ui.SetText(approve, tr("approve"))
	ui.Send(approve, 0x00F1, 0, 0) // BM_SETCHECK unchecked
	review = nil
	updateSign()
	if test {
		setStatus(tr("signedTest"))
	} else {
		setStatus(fmt.Sprintf(tr("signed"), m.App, m.Version, m.Seq))
	}
}

// ---- verify ----

func doVerify() {
	dir, ok := ui.PickFolder(wnd, tr("pickVerify"))
	if !ok {
		return
	}
	pubPath, ok := ui.PickFile(wnd, tr("pickPub"), "minisign public key (*.pub)", "*.pub", "*", "*.*")
	if !ok {
		return
	}
	pub, _, err := release.ReadPublicKey(pubPath)
	if err != nil {
		ui.Warn(wnd, "Release Forge", err.Error())
		return
	}
	signed := dir
	if _, err := os.Stat(filepath.Join(dir, release.ExportDir, release.ManifestFile)); err == nil {
		signed = filepath.Join(dir, release.ExportDir)
	}
	files := dir
	if filepath.Base(signed) == release.ExportDir && signed != dir {
		files = dir
	} else if filepath.Base(dir) == release.ExportDir {
		files = filepath.Dir(dir)
	}
	v := release.Verify(signed, files, pub)
	ui.SetText(memo, verifyReport(v))
	if v.OK() {
		setStatus(tr("verifyOK"))
	} else {
		setStatus(tr("verifyBad"))
	}
}

func verifyReport(v *release.VerifyResult) string {
	var b strings.Builder
	if m := v.Manifest; m != nil {
		fmt.Fprintf(&b, "App: %s   Version: %s   Seq: %d   Key: %s\r\n\r\n", m.App, m.Version, m.Seq, m.KeyID)
	}
	for _, f := range v.Findings {
		fmt.Fprintf(&b, "  %s%s\r\n", tag(f.Sev), f.Text)
	}
	if v.OK() {
		b.WriteString("\r\n" + tr("verifyOK") + "\r\n")
	} else {
		b.WriteString("\r\n" + tr("verifyBad") + "\r\n")
	}
	return b.String()
}

func saveState() {
	if err := st.Save(stDir); err != nil {
		setStatus(tr("stateSave") + err.Error())
	}
}
