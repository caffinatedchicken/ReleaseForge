package release

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/caffinatedchicken/ReleaseForge/internal/third_party/minisign"
)

// KeyIDString formats a minisign key id like minisign does (16 hex digits).
func KeyIDString(id uint64) string { return fmt.Sprintf("%016X", id) }

// LoadPrivateKey decrypts a minisign secret key file. Unencrypted key files
// are refused: Forge only works with passphrase-protected keys.
func LoadPrivateKey(path, passphrase string) (minisign.PrivateKey, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return minisign.PrivateKey{}, err
	}
	if !minisign.IsEncrypted(b) {
		return minisign.PrivateKey{}, errors.New("the key file is not encrypted – Forge refuses unprotected keys")
	}
	k, err := minisign.DecryptKey(passphrase, b)
	if err != nil {
		return minisign.PrivateKey{}, errors.New("wrong passphrase or damaged key file")
	}
	return k, nil
}

// SignManifest signs exactly these manifest bytes.
func SignManifest(key minisign.PrivateKey, manifest []byte) ([]byte, error) {
	m, err := ParseManifest(manifest)
	if err != nil {
		return nil, fmt.Errorf("refusing to sign: %w", err)
	}
	if m.KeyID != KeyIDString(key.ID()) {
		return nil, errors.New("refusing to sign: the manifest names another key id")
	}
	return minisign.SignWithComments(key, manifest, m.TrustedComment(), "signed by BAWK Release Forge"), nil
}

// Export writes manifest, signature and a short note into dir\signed. It
// never overwrites existing files.
func Export(dir string, manifest, sig []byte, pubKeyText string) (string, error) {
	out := filepath.Join(dir, ExportDir)
	if err := os.MkdirAll(out, 0o755); err != nil {
		return "", err
	}
	note, err := Note(manifest, pubKeyText)
	if err != nil {
		return "", err
	}
	for _, w := range []struct {
		name string
		data []byte
	}{{ManifestFile, manifest}, {SignatureFile, sig}, {NoteFile, note}} {
		if err := WriteNew(filepath.Join(out, w.name), w.data); err != nil {
			return "", fmt.Errorf("%s: %w (Forge never overwrites – move the old signed folder away)", w.name, err)
		}
	}
	return out, nil
}

// Note is the short human-readable text that goes next to a signature.
func Note(manifest []byte, pubKeyText string) ([]byte, error) {
	m, err := ParseManifest(manifest)
	if err != nil {
		return nil, err
	}
	note := fmt.Sprintf("BAWK release signature\n\nApp: %s\nVersion: %s\nSeq: %d\nKey id: %s\n",
		m.App, m.Version, m.Seq, m.KeyID)
	if m.Test {
		note += "\n*** SIGNED WITH A TEST KEY – NOT A REAL RELEASE SIGNATURE ***\n"
	}
	note += "\nVerify with minisign:\n  minisign -Vm manifest.json -p bawk-release.pub\nthen check each file's SHA-256 against manifest.json.\n"
	if pubKeyText != "" {
		note += "\nPublic key used:\n" + pubKeyText + "\n"
	}
	return []byte(note), nil
}

// WriteNew writes a new file and refuses to overwrite an existing one.
func WriteNew(path string, data []byte) error {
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

// VerifyResult is the outcome of checking a signed release.
type VerifyResult struct {
	Manifest *Manifest
	Findings []Finding
}

// OK reports whether every check passed.
func (v *VerifyResult) OK() bool {
	if v.Manifest == nil {
		return false
	}
	for _, f := range v.Findings {
		if f.Sev == Error {
			return false
		}
	}
	return true
}

// Verify checks a signed release: signature against the public key, the
// signed comment against the manifest, and every file's hash. signedDir
// holds manifest.json and its .minisig; filesDir holds the files.
func Verify(signedDir, filesDir string, pub minisign.PublicKey) *VerifyResult {
	v := &VerifyResult{}
	add := func(s Severity, f string, a ...any) {
		v.Findings = append(v.Findings, Finding{s, fmt.Sprintf(f, a...)})
	}
	mb, err := os.ReadFile(filepath.Join(signedDir, ManifestFile))
	if err != nil {
		add(Error, "manifest: %v", err)
		return v
	}
	sb, err := os.ReadFile(filepath.Join(signedDir, SignatureFile))
	if err != nil {
		add(Error, "signature: %v", err)
		return v
	}
	if !minisign.Verify(pub, mb, sb) {
		add(Error, "signature does NOT verify with this public key")
		return v
	}
	add(OK, "signature verifies with key %s", KeyIDString(pub.ID()))
	m, err := ParseManifest(mb)
	if err != nil {
		add(Error, "manifest: %v", err)
		return v
	}
	v.Manifest = m
	var sig minisign.Signature
	if err := sig.UnmarshalText(sb); err == nil {
		if sig.TrustedComment != m.TrustedComment() {
			add(Error, "signed comment %q does not match the manifest", sig.TrustedComment)
		}
	}
	if m.KeyID != KeyIDString(pub.ID()) {
		add(Error, "manifest names key %s, signature is from %s", m.KeyID, KeyIDString(pub.ID()))
	}
	if m.Test {
		add(Warn, "signed with a TEST key – not a real release signature")
	}
	for _, f := range m.Files {
		size, sum, err := HashFile(filepath.Join(filesDir, f.Name))
		switch {
		case err != nil:
			add(Error, "%s: %v", f.Name, err)
		case sum != f.SHA256 || size != f.Size:
			add(Error, "%s: does NOT match the signed manifest", f.Name)
		default:
			add(OK, "%s: matches the signed manifest", f.Name)
		}
	}
	return v
}

// GenerateTestKey creates a passphrase-protected key pair marked as a TEST
// key. It is for trying Forge out – the real key ceremony is a separate step.
func GenerateTestKey(dir, passphrase string) (pubPath, secPath string, err error) {
	if len(passphrase) < 8 {
		return "", "", errors.New("use a passphrase of at least 8 characters, also for a test key")
	}
	pub, priv, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	enc, err := minisign.EncryptKey(passphrase, priv)
	if err != nil {
		return "", "", err
	}
	pubText, _ := pub.MarshalText()
	id := KeyIDString(pub.ID())
	pubPath = filepath.Join(dir, "bawk-TEST-"+id+".pub")
	secPath = filepath.Join(dir, "bawk-TEST-"+id+".key")
	pubFile := "untrusted comment: BAWK TEST KEY " + id + " - not for real releases\n" + lastLine(string(pubText)) + "\n"
	for _, w := range []struct {
		p    string
		data []byte
		mode os.FileMode
	}{{secPath, enc, 0o600}, {pubPath, []byte(pubFile), 0o644}} {
		f, err := os.OpenFile(w.p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, w.mode)
		if err != nil {
			return "", "", err
		}
		_, err = f.Write(w.data)
		f.Close()
		if err != nil {
			return "", "", err
		}
	}
	return pubPath, secPath, nil
}

func lastLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.LastIndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[i+1:])
	}
	return s
}

// ReadPublicKey reads a minisign public key file.
func ReadPublicKey(path string) (minisign.PublicKey, string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return minisign.PublicKey{}, "", err
	}
	var k minisign.PublicKey
	if err := k.UnmarshalText([]byte(lastLine(string(b)))); err != nil {
		return minisign.PublicKey{}, "", fmt.Errorf("not a minisign public key: %w", err)
	}
	return k, strings.TrimSpace(string(b)), nil
}
