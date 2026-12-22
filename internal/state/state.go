// Package state keeps Release Forge's small local memory: the highest seq it
// has signed per app (rollback protection), which key ids are TEST keys, and
// the last used paths. No secrets are ever stored here.
package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// State is the whole file.
type State struct {
	Version   int              `json:"version"`
	LastSeq   map[string]int64 `json:"lastSeq"`   // app -> highest seq signed with a real key
	TestKeys  []string         `json:"testKeys"`  // key ids created as TEST keys
	KeyPath   string           `json:"keyPath"`   // last used secret key file (a path, not a key)
	Candidate string           `json:"candidate"` // last candidate folder
}

const fileName = "ReleaseForge.state.json"

// Dir is %APPDATA%\ReleaseForge (never next to the exe: the record of what
// was signed must not travel with a copied program folder).
func Dir() string {
	if c, err := os.UserConfigDir(); err == nil {
		return filepath.Join(c, "ReleaseForge")
	}
	return "."
}

// Load reads the state; a missing file is an empty state.
func Load(dir string) (*State, error) {
	s := &State{Version: 1, LastSeq: map[string]int64{}}
	b, err := os.ReadFile(filepath.Join(dir, fileName))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, s); err != nil {
		return &State{Version: 1, LastSeq: map[string]int64{}}, err
	}
	if s.LastSeq == nil {
		s.LastSeq = map[string]int64{}
	}
	return s, nil
}

// Save writes atomically (temp file + rename).
func (s *State) Save(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	tmp, err := os.CreateTemp(dir, ".state-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	tmp.Close()
	return os.Rename(tmp.Name(), filepath.Join(dir, fileName))
}

// Last returns the highest real seq signed for app.
func (s *State) Last(app string) int64 { return s.LastSeq[app] }

// Signed records a real signature; it never lowers the stored seq.
func (s *State) Signed(app string, seq int64) {
	if seq > s.LastSeq[app] {
		s.LastSeq[app] = seq
	}
}

// IsTestKey reports whether a key id was created as a TEST key.
func (s *State) IsTestKey(id string) bool {
	for _, k := range s.TestKeys {
		if k == id {
			return true
		}
	}
	return false
}

// AddTestKey remembers a TEST key id.
func (s *State) AddTestKey(id string) {
	if !s.IsTestKey(id) {
		s.TestKeys = append(s.TestKeys, id)
	}
}
