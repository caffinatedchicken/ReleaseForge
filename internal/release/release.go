// Package release is Release Forge's core: read a release candidate, check it,
// build the manifest, sign it with a minisign key and verify signed releases.
// It never runs anything from a candidate and opens no network connection.
package release

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// File names used in a candidate folder and in the export folder.
const (
	CandidateFile = "candidate.json"
	ManifestFile  = "manifest.json"
	SignatureFile = "manifest.json.minisig"
	NoteFile      = "RELEASE-SIGNATURE.txt"
	ExportDir     = "signed"

	CandidateFormat = "bawk-candidate/1"
	ManifestFormat  = "bawk-manifest/1"
	Publisher       = "BAWK Collective (caffinatedchicken)"
)

// FileEntry is one distributed file.
type FileEntry struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Candidate is what CI reports about an unsigned build. Everything in it is
// *reported* – Forge re-checks what it can (the files) and labels the rest.
type Candidate struct {
	Format  string      `json:"format"`
	App     string      `json:"app"`
	Version string      `json:"version"`
	Seq     int64       `json:"seq"`
	Commit  string      `json:"commit,omitempty"`
	Build   string      `json:"build,omitempty"`
	Tests   string      `json:"tests,omitempty"` // e.g. "passed", as reported by CI
	Files   []FileEntry `json:"files"`
}

// Manifest is what gets signed.
type Manifest struct {
	Format        string      `json:"format"`
	Publisher     string      `json:"publisher"`
	App           string      `json:"app"`
	Version       string      `json:"version"`
	Seq           int64       `json:"seq"`
	Commit        string      `json:"commit,omitempty"`
	Build         string      `json:"build,omitempty"`
	KeyID         string      `json:"keyId"`
	MinVersionSeq int64       `json:"minVersionSeq,omitempty"`
	Test          bool        `json:"test,omitempty"` // signed with a test key – never trust as a real release
	Files         []FileEntry `json:"files"`
}

var (
	appRe     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)
	versionRe = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.+-]{0,63}$`)
	hexRe     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	commitRe  = regexp.MustCompile(`^[0-9a-f]{7,64}$`)
)

// ValidName reports whether a release file name is a plain file name.
func ValidName(n string) bool {
	if n == "" || n == "." || n == ".." || len(n) > 200 || strings.ContainsAny(n, `/\:*?"<>|`) {
		return false
	}
	for _, r := range n {
		if r < 32 || r == 0x7f {
			return false
		}
	}
	return n != CandidateFile && n != ManifestFile && n != SignatureFile && n != NoteFile
}

// Validate checks the fields Forge relies on.
func (c *Candidate) Validate() error {
	switch {
	case c.Format != CandidateFormat:
		return fmt.Errorf("unknown candidate format %q", c.Format)
	case !appRe.MatchString(c.App):
		return fmt.Errorf("app id %q: only a–z, 0–9 and -", c.App)
	case !versionRe.MatchString(c.Version):
		return fmt.Errorf("version %q is not allowed", c.Version)
	case c.Seq < 1:
		return errors.New("seq must be 1 or higher")
	case c.Commit != "" && !commitRe.MatchString(c.Commit):
		return fmt.Errorf("commit %q is not a git hash", c.Commit)
	case len(c.Files) == 0:
		return errors.New("no files listed")
	}
	seen := map[string]bool{}
	for _, f := range c.Files {
		if !ValidName(f.Name) {
			return fmt.Errorf("file name %q is not allowed", f.Name)
		}
		if seen[strings.ToLower(f.Name)] {
			return fmt.Errorf("file %q listed twice", f.Name)
		}
		seen[strings.ToLower(f.Name)] = true
		if !hexRe.MatchString(f.SHA256) || f.Size < 0 {
			return fmt.Errorf("file %q: bad size or SHA-256", f.Name)
		}
	}
	return nil
}

// HashFile returns size and SHA-256 of a file.
func HashFile(path string) (int64, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return 0, "", err
	}
	return n, hex.EncodeToString(h.Sum(nil)), nil
}

// ReadCandidate reads candidate.json from dir (strict: unknown fields refused).
func ReadCandidate(dir string) (*Candidate, error) {
	b, err := os.ReadFile(filepath.Join(dir, CandidateFile))
	if err != nil {
		return nil, err
	}
	if len(b) > 1<<20 {
		return nil, errors.New("candidate.json is too large")
	}
	var c Candidate
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil {
		return nil, fmt.Errorf("candidate.json: %w", err)
	}
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("candidate.json: %w", err)
	}
	return &c, nil
}

// Severity of a finding.
type Severity int

const (
	OK Severity = iota
	Info
	Warn
	Error // blocks signing
)

// Finding is one line of the review.
type Finding struct {
	Sev  Severity
	Text string
}

// Review is everything Forge found about a candidate.
type Review struct {
	Dir       string
	Candidate *Candidate  // as reported by CI (nil if absent)
	Files     []FileEntry // measured by Forge
	Findings  []Finding
}

// CanSign is false when any finding is an error.
func (r *Review) CanSign() bool {
	for _, f := range r.Findings {
		if f.Sev == Error {
			return false
		}
	}
	return r.Candidate != nil && len(r.Files) > 0
}

func (r *Review) add(s Severity, format string, a ...any) {
	r.Findings = append(r.Findings, Finding{s, fmt.Sprintf(format, a...)})
}

// Inspect checks a candidate folder. lastSeq is the highest seq Forge has
// already signed for this app (0 = none). It only reads files.
func Inspect(dir string, lastSeq func(app string) int64) *Review {
	r := &Review{Dir: dir}
	c, err := ReadCandidate(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			r.add(Error, "No candidate.json – Forge only signs what CI reported, so it has something to compare with.")
		} else {
			r.add(Error, "%v", err)
		}
		return r
	}
	r.Candidate = c
	listed := map[string]bool{}
	for _, f := range c.Files {
		listed[strings.ToLower(f.Name)] = true
		p := filepath.Join(dir, f.Name)
		st, err := os.Lstat(p)
		if err != nil {
			r.add(Error, "%s: missing (%v)", f.Name, err)
			continue
		}
		if !st.Mode().IsRegular() {
			r.add(Error, "%s: not a regular file (links are never followed)", f.Name)
			continue
		}
		size, sum, err := HashFile(p)
		if err != nil {
			r.add(Error, "%s: cannot read (%v)", f.Name, err)
			continue
		}
		r.Files = append(r.Files, FileEntry{Name: f.Name, Size: size, SHA256: sum})
		switch {
		case sum != f.SHA256:
			r.add(Error, "%s: SHA-256 differs from candidate.json – the file is not the one CI built", f.Name)
		case size != f.Size:
			r.add(Error, "%s: size differs from candidate.json", f.Name)
		default:
			r.add(OK, "%s: size and SHA-256 match candidate.json", f.Name)
		}
	}
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || listed[strings.ToLower(n)] || n == CandidateFile {
			continue
		}
		r.add(Warn, "%s: in the folder but not in candidate.json – it will NOT be covered by the signature", n)
	}
	if last := lastSeq(c.App); c.Seq <= last {
		r.add(Error, "seq %d is not higher than the last signed %s release (seq %d) – downgrade or repeat refused", c.Seq, c.App, last)
	} else if last > 0 {
		r.add(OK, "seq %d is higher than the last signed (%d)", c.Seq, last)
	} else {
		r.add(Info, "first release of %s signed with this Forge (no earlier seq known)", c.App)
	}
	if c.Commit == "" {
		r.add(Warn, "no commit id reported")
	}
	if c.Tests != "" {
		r.add(Info, "tests: %q – reported by CI, not independently verified", c.Tests)
	} else {
		r.add(Warn, "no test result reported by CI")
	}
	r.add(Info, "independent build: not performed (reproducible-build check comes later)")
	return r
}

// NewManifest builds the manifest from a review that CanSign.
func NewManifest(r *Review, keyID string, test bool) (*Manifest, error) {
	if !r.CanSign() {
		return nil, errors.New("the review has errors – nothing to sign")
	}
	c := r.Candidate
	files := append([]FileEntry(nil), r.Files...)
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	return &Manifest{Format: ManifestFormat, Publisher: Publisher, App: c.App, Version: c.Version, Seq: c.Seq,
		Commit: c.Commit, Build: c.Build, KeyID: keyID, Test: test, Files: files}, nil
}

// Bytes is the exact manifest text that is signed (stable field order).
func (m *Manifest) Bytes() []byte {
	b, _ := json.MarshalIndent(m, "", "  ")
	return append(b, '\n')
}

// TrustedComment repeats the essentials inside the signed comment.
func (m *Manifest) TrustedComment() string {
	t := fmt.Sprintf("bawk-manifest app=%s version=%s seq=%d", m.App, m.Version, m.Seq)
	if m.Test {
		t = "TEST-KEY " + t
	}
	return t
}

// ParseManifest reads a manifest strictly.
func ParseManifest(b []byte) (*Manifest, error) {
	var m Manifest
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&m); err != nil {
		return nil, err
	}
	if m.Format != ManifestFormat {
		return nil, fmt.Errorf("unknown manifest format %q", m.Format)
	}
	if !appRe.MatchString(m.App) || !versionRe.MatchString(m.Version) || m.Seq < 1 || len(m.Files) == 0 {
		return nil, errors.New("manifest fields are not valid")
	}
	for _, f := range m.Files {
		if !ValidName(f.Name) || !hexRe.MatchString(f.SHA256) {
			return nil, fmt.Errorf("manifest file entry %q is not valid", f.Name)
		}
	}
	return &m, nil
}
