package state

import "testing"

func TestRoundTrip(t *testing.T) {
	d := t.TempDir()
	s, err := Load(d)
	if err != nil || s.Last("x") != 0 {
		t.Fatal(err)
	}
	s.Signed("cluckify", 7)
	s.Signed("cluckify", 3) // never lowers
	s.AddTestKey("ABC")
	s.AddTestKey("ABC")
	if err := s.Save(d); err != nil {
		t.Fatal(err)
	}
	r, err := Load(d)
	if err != nil || r.Last("cluckify") != 7 || !r.IsTestKey("ABC") || len(r.TestKeys) != 1 {
		t.Fatalf("%+v %v", r, err)
	}
}
