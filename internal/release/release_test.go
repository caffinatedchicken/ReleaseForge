package release

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pass = "correct-horse-battery"

func candidateDir(t *testing.T, seq int64) string {
	t.Helper()
	d := t.TempDir()
	files := map[string]string{"CluckingFiles.exe": "MZ fake exe", "CluckingFiles.exe.sha256": "abc  CluckingFiles.exe\n"}
	c := Candidate{Format: CandidateFormat, App: "cluckingfiles", Version: "0.1.0-alpha.23", Seq: seq,
		Commit: "0123456789abcdef0123456789abcdef01234567", Build: "42", Tests: "passed"}
	for n, s := range files {
		p := filepath.Join(d, n)
		os.WriteFile(p, []byte(s), 0o644)
		size, sum, _ := HashFile(p)
		c.Files = append(c.Files, FileEntry{n, size, sum})
	}
	b, _ := json.Marshal(c)
	os.WriteFile(filepath.Join(d, CandidateFile), b, 0o644)
	return d
}

func none(string) int64 { return 0 }

func sev(r []Finding, s Severity) int {
	n := 0
	for _, f := range r {
		if f.Sev == s {
			n++
		}
	}
	return n
}

func TestFullCycle(t *testing.T) {
	d := candidateDir(t, 23)
	r := Inspect(d, none)
	if !r.CanSign() {
		t.Fatalf("should be signable: %+v", r.Findings)
	}
	keys := t.TempDir()
	pubPath, secPath, err := GenerateTestKey(keys, pass)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LoadPrivateKey(secPath, "wrong-passphrase"); err == nil {
		t.Fatal("wrong passphrase accepted")
	}
	key, err := LoadPrivateKey(secPath, pass)
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewManifest(r, KeyIDString(key.ID()), true)
	if err != nil {
		t.Fatal(err)
	}
	mb := m.Bytes()
	sig, err := SignManifest(key, mb)
	if err != nil {
		t.Fatal(err)
	}
	pub, pubText, err := ReadPublicKey(pubPath)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Export(d, mb, sig, pubText)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Export(d, mb, sig, pubText); err == nil {
		t.Fatal("export overwrote an existing signed folder")
	}
	v := Verify(out, d, pub)
	if !v.OK() || sev(v.Findings, Warn) != 1 { // the TEST-key warning
		t.Fatalf("verify: %+v", v.Findings)
	}
	note, _ := os.ReadFile(filepath.Join(out, NoteFile))
	if !strings.Contains(string(note), "TEST KEY") {
		t.Fatal("test note missing")
	}

	// a changed file after signing is caught
	os.WriteFile(filepath.Join(d, "CluckingFiles.exe"), []byte("MZ evil"), 0o644)
	if Verify(out, d, pub).OK() {
		t.Fatal("tampered file passed")
	}
	// another key does not verify
	p2, _, _ := GenerateTestKey(t.TempDir(), pass)
	other, _, _ := ReadPublicKey(p2)
	if Verify(out, d, other).OK() {
		t.Fatal("wrong key passed")
	}
	// a changed manifest does not verify
	os.WriteFile(filepath.Join(out, ManifestFile), []byte(strings.Replace(string(mb), "\"seq\": 23", "\"seq\": 99", 1)), 0o644)
	if Verify(out, d, pub).OK() {
		t.Fatal("tampered manifest passed")
	}
}

func TestInspectRefusals(t *testing.T) {
	// no candidate.json
	if Inspect(t.TempDir(), none).CanSign() {
		t.Fatal("empty folder signable")
	}
	// downgrade / repeat
	d := candidateDir(t, 5)
	if Inspect(d, func(string) int64 { return 5 }).CanSign() {
		t.Fatal("repeat seq accepted")
	}
	if !Inspect(d, func(string) int64 { return 4 }).CanSign() {
		t.Fatal("higher seq refused")
	}
	// file changed after CI
	os.WriteFile(filepath.Join(d, "CluckingFiles.exe"), []byte("other"), 0o644)
	if Inspect(d, none).CanSign() {
		t.Fatal("changed file accepted")
	}
	// extra file is a warning, not part of the signature
	d2 := candidateDir(t, 6)
	os.WriteFile(filepath.Join(d2, "extra.dll"), []byte("x"), 0o644)
	r := Inspect(d2, none)
	if !r.CanSign() || sev(r.Findings, Warn) != 1 || len(r.Files) != 2 {
		t.Fatalf("extra file: %+v", r.Findings)
	}
}

func TestCandidateValidation(t *testing.T) {
	good := Candidate{Format: CandidateFormat, App: "cluckify", Version: "0.3.0", Seq: 1,
		Files: []FileEntry{{"Cluckify.exe", 1, strings.Repeat("a", 64)}}}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := []func(c *Candidate){
		func(c *Candidate) { c.App = "Cluck Ify" },
		func(c *Candidate) { c.Seq = 0 },
		func(c *Candidate) { c.Files[0].Name = `..\evil.exe` },
		func(c *Candidate) { c.Files[0].Name = "manifest.json" },
		func(c *Candidate) { c.Files[0].SHA256 = "nothex" },
		func(c *Candidate) { c.Commit = "not a hash" },
		func(c *Candidate) { c.Files = append(c.Files, FileEntry{"CLUCKIFY.EXE", 1, strings.Repeat("b", 64)}) },
		func(c *Candidate) { c.Format = "other/1" },
	}
	for i, f := range bad {
		c := good
		c.Files = append([]FileEntry(nil), good.Files...)
		f(&c)
		if c.Validate() == nil {
			t.Errorf("bad case %d accepted", i)
		}
	}
	// unknown fields in candidate.json are refused
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, CandidateFile), []byte(`{"format":"bawk-candidate/1","app":"x","version":"1","seq":1,"files":[],"autosign":true}`), 0o644)
	if _, err := ReadCandidate(d); err == nil {
		t.Fatal("unknown field accepted")
	}
}

func TestSignRefusesForeignManifest(t *testing.T) {
	_, sec, _ := GenerateTestKey(t.TempDir(), pass)
	k, _ := LoadPrivateKey(sec, pass)
	m := Manifest{Format: ManifestFormat, App: "x", Version: "1", Seq: 1, KeyID: "0000000000000000",
		Files: []FileEntry{{"a.exe", 1, strings.Repeat("a", 64)}}}
	if _, err := SignManifest(k, m.Bytes()); err == nil {
		t.Fatal("signed a manifest naming another key")
	}
	if _, err := SignManifest(k, []byte("not json")); err == nil {
		t.Fatal("signed garbage")
	}
	if _, _, err := GenerateTestKey(t.TempDir(), "short"); err == nil {
		t.Fatal("short passphrase accepted")
	}
}

func TestUnencryptedKeyRefused(t *testing.T) {
	p := filepath.Join("..", "third_party", "minisign", "internal", "testdata", "minisign-nopassword-0.key")
	if _, err := os.Stat(p); err != nil {
		t.Skip("testdata missing")
	}
	if _, err := LoadPrivateKey(p, ""); err == nil {
		t.Fatal("unencrypted key accepted")
	}
}
