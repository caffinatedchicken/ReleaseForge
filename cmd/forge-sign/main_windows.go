// forge-sign is Release Forge's signer: the only program that ever touches a
// private key. It asks for the passphrase in its own window, shows exactly
// what will be signed, signs those bytes and exits. No network, no plugins,
// it runs nothing it is given.
//
//	forge-sign.exe -manifest <manifest.json> -key <secret.key> -out <manifest.json.minisig>
//	forge-sign.exe -newtestkey <folder>
//
// Exit codes: 0 done, 1 error, 2 cancelled.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/caffinatedchicken/ReleaseForge/internal/release"
	"github.com/caffinatedchicken/ReleaseForge/internal/version"
	ui "github.com/caffinatedchicken/ReleaseForge/internal/winui"
)

var texts = map[string][2]string{ // en, da
	"title":      {"BAWK Release Forge – Signer", "BAWK Release Forge – Signering"},
	"youSign":    {"You are about to sign:", "Du er ved at signere:"},
	"files":      {"Files", "Filer"},
	"digest":     {"Manifest SHA-256 (exactly these bytes are signed)", "Manifest SHA-256 (præcis disse bytes signeres)"},
	"key":        {"Key file", "Nøglefil"},
	"testWarn":   {"*** TEST KEY – this is not a real release signature ***", "*** TESTNØGLE – dette er ikke en rigtig release-signatur ***"},
	"approve":    {"Signing approves these files. It does not prove the source code or the build were safe.", "Signering godkender disse filer. Den beviser ikke, at kildekoden eller buildet var sikre."},
	"pass":       {"Key passphrase:", "Nøglens adgangsfrase:"},
	"pass2":      {"Repeat passphrase:", "Gentag adgangsfrasen:"},
	"sign":       {"&Sign", "&Signér"},
	"create":     {"&Create test key", "&Lav testnøgle"},
	"cancel":     {"Cancel", "Annullér"},
	"wrong":      {"%v\n\nTry again (%d left).", "%v\n\nPrøv igen (%d forsøg tilbage)."},
	"newTitle":   {"BAWK Release Forge – New TEST key", "BAWK Release Forge – Ny TESTNØGLE"},
	"newInfo":    {"This creates a TEST key pair for trying Release Forge out.\r\n\r\nManifests signed with it are marked TEST and never count as real releases. The real BAWK keys are made later in the key ceremony.\r\n\r\nFolder: %s\r\n\r\nChoose a passphrase (at least 8 characters). The key file is saved encrypted with it.", "Dette laver et TEST-nøglepar, så du kan prøve Release Forge.\r\n\r\nManifester signeret med den bliver mærket TEST og tæller aldrig som rigtige releases. De rigtige BAWK-nøgler laves senere i nøgleceremonien.\r\n\r\nMappe: %s\r\n\r\nVælg en adgangsfrase (mindst 8 tegn). Nøglefilen gemmes krypteret med den."},
	"mismatch":   {"The two passphrases differ.", "De to adgangsfraser er forskellige."},
	"created":    {"Test key created:\n\n%s\n%s", "Testnøgle lavet:\n\n%s\n%s"},
	"badArgs":    {"forge-sign is started by Release Forge, not by itself.", "forge-sign startes af Release Forge, ikke alene."},
	"loadFailed": {"Cannot read the manifest: %v", "Kan ikke læse manifestet: %v"},
}

func tr(k string) string {
	t := texts[k]
	if ui.Lang == "da" {
		return t[1]
	}
	return t[0]
}

var exitCode = 2

func main() {
	runtime.LockOSThread()
	ui.Init()
	manifest := flag.String("manifest", "", "")
	key := flag.String("key", "", "")
	out := flag.String("out", "", "")
	newTest := flag.String("newtestkey", "", "")
	flag.Parse()
	switch {
	case *newTest != "":
		newTestKey(*newTest)
	case *manifest != "" && *key != "" && *out != "":
		sign(*manifest, *key, *out)
	default:
		ui.Warn(0, tr("title"), tr("badArgs"))
		os.Exit(1)
	}
	os.Exit(exitCode)
}

func sign(manifestPath, keyPath, outPath string) {
	mb, err := os.ReadFile(manifestPath) // these bytes – and only these – are signed
	if err == nil && len(mb) > 1<<20 {
		err = fmt.Errorf("manifest too large")
	}
	var m *release.Manifest
	if err == nil {
		m, err = release.ParseManifest(mb)
	}
	if err != nil {
		ui.Warn(0, tr("title"), fmt.Sprintf(tr("loadFailed"), err))
		exitCode = 1
		return
	}
	sum := sha256.Sum256(mb)
	var b strings.Builder
	fmt.Fprintf(&b, "%s\r\n\r\n", tr("youSign"))
	if m.Test {
		fmt.Fprintf(&b, "%s\r\n\r\n", tr("testWarn"))
	}
	fmt.Fprintf(&b, "App: %s\r\nVersion: %s\r\nSeq: %d\r\nCommit: %s\r\nKey id: %s\r\n\r\n%s:\r\n", m.App, m.Version, m.Seq, m.Commit, m.KeyID, tr("files"))
	for _, f := range m.Files {
		fmt.Fprintf(&b, "  %s  (%d bytes)\r\n    %s\r\n", f.Name, f.Size, f.SHA256)
	}
	fmt.Fprintf(&b, "\r\n%s:\r\n  %s\r\n\r\n%s: %s\r\n\r\n%s", tr("digest"), hex.EncodeToString(sum[:]), tr("key"), keyPath, tr("approve"))

	var memo, pass, okBtn, cancel ui.HWND
	tries := 3
	var w ui.HWND
	w = ui.NewWindow("ForgeSigner", tr("title")+" "+version.Version, 620, 560, true, func(h ui.HWND, msg uint32, wp, lp uintptr) (uintptr, bool) {
		switch msg {
		case ui.WmCreate:
			memo = ui.Memo(h, 100)
			ui.SetText(memo, b.String())
			lbl := ui.Label(h, tr("pass"))
			pass = ui.Password(h, 101)
			okBtn = ui.DefButton(h, tr("sign"), ui.IDOK)
			cancel = ui.Button(h, tr("cancel"), ui.IDCANCEL)
			cw, ch := ui.ClientSize(h)
			p := ui.S(10)
			ui.Move(memo, p, p, cw-2*p, ch-ui.S(110))
			ui.Move(lbl, p, ch-ui.S(90), cw-2*p, ui.S(20))
			ui.Move(pass, p, ch-ui.S(68), cw-2*p, ui.S(24))
			ui.Move(okBtn, cw-p-ui.S(220), ch-ui.S(36), ui.S(105), ui.S(28))
			ui.Move(cancel, cw-p-ui.S(105), ch-ui.S(36), ui.S(105), ui.S(28))
			ui.Focus(pass)
			return 0, true
		case ui.WmCommand:
			switch int(wp & 0xFFFF) {
			case ui.IDOK:
				pw := ui.TakeSecret(pass)
				k, err := release.LoadPrivateKey(keyPath, pw)
				pw = ""
				if err != nil {
					tries--
					if tries == 0 {
						ui.Warn(h, tr("title"), err.Error())
						exitCode = 1
						ui.Close(h)
						return 0, true
					}
					ui.Warn(h, tr("title"), fmt.Sprintf(tr("wrong"), err, tries))
					ui.Focus(pass)
					return 0, true
				}
				sig, err := release.SignManifest(k, mb)
				if err == nil {
					err = writeNew(outPath, sig)
				}
				if err != nil {
					ui.Warn(h, tr("title"), err.Error())
					exitCode = 1
				} else {
					exitCode = 0
				}
				ui.Close(h)
				return 0, true
			case ui.IDCANCEL:
				ui.Close(h)
				return 0, true
			}
		case ui.WmClose:
			ui.Close(h)
			return 0, true
		case ui.WmDestroy:
			ui.Quit()
			return 0, true
		}
		return 0, false
	})
	ui.Show(w)
	ui.Run(w)
}

func newTestKey(dir string) {
	var pass, pass2 ui.HWND
	var w ui.HWND
	w = ui.NewWindow("ForgeTestKey", tr("newTitle"), 560, 400, true, func(h ui.HWND, msg uint32, wp, lp uintptr) (uintptr, bool) {
		switch msg {
		case ui.WmCreate:
			memo := ui.Memo(h, 100)
			ui.SetText(memo, fmt.Sprintf(tr("newInfo"), dir))
			l1 := ui.Label(h, tr("pass"))
			pass = ui.Password(h, 101)
			l2 := ui.Label(h, tr("pass2"))
			pass2 = ui.Password(h, 102)
			ok := ui.DefButton(h, tr("create"), ui.IDOK)
			cancel := ui.Button(h, tr("cancel"), ui.IDCANCEL)
			cw, ch := ui.ClientSize(h)
			p := ui.S(10)
			ui.Move(memo, p, p, cw-2*p, ch-ui.S(170))
			ui.Move(l1, p, ch-ui.S(152), cw-2*p, ui.S(20))
			ui.Move(pass, p, ch-ui.S(130), cw-2*p, ui.S(24))
			ui.Move(l2, p, ch-ui.S(100), cw-2*p, ui.S(20))
			ui.Move(pass2, p, ch-ui.S(78), cw-2*p, ui.S(24))
			ui.Move(ok, cw-p-ui.S(250), ch-ui.S(40), ui.S(135), ui.S(28))
			ui.Move(cancel, cw-p-ui.S(105), ch-ui.S(40), ui.S(105), ui.S(28))
			ui.Focus(pass)
			return 0, true
		case ui.WmCommand:
			switch int(wp & 0xFFFF) {
			case ui.IDOK:
				a, b := ui.TakeSecret(pass), ui.TakeSecret(pass2)
				if a != b {
					ui.Warn(h, tr("newTitle"), tr("mismatch"))
					ui.Focus(pass)
					return 0, true
				}
				pub, sec, err := release.GenerateTestKey(dir, a)
				a, b = "", ""
				if err != nil {
					ui.Warn(h, tr("newTitle"), err.Error())
					ui.Focus(pass)
					return 0, true
				}
				ui.Info(h, tr("newTitle"), fmt.Sprintf(tr("created"), sec, pub))
				exitCode = 0
				ui.Close(h)
				return 0, true
			case ui.IDCANCEL:
				ui.Close(h)
				return 0, true
			}
		case ui.WmClose:
			ui.Close(h)
			return 0, true
		case ui.WmDestroy:
			ui.Quit()
			return 0, true
		}
		return 0, false
	})
	ui.Show(w)
	ui.Run(w)
}

func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
