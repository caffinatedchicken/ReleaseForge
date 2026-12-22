// forge-candidate writes candidate.json for an unsigned release build. It is
// meant for CI: it hashes the files and records what CI reports. It never
// signs anything – signing happens locally in Release Forge.
//
//	forge-candidate -dir dist -app cluckingfiles -version 0.1.0-alpha.24 -seq 24 \
//	    -commit $GITHUB_SHA -build $GITHUB_RUN_ID -tests passed CluckingFiles.exe CluckingFiles.exe.sha256
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/caffinatedchicken/ReleaseForge/internal/release"
)

func main() {
	dir := flag.String("dir", ".", "folder holding the release files")
	c := release.Candidate{Format: release.CandidateFormat}
	flag.StringVar(&c.App, "app", "", "app id (a-z, 0-9, -)")
	flag.StringVar(&c.Version, "version", "", "version")
	flag.Int64Var(&c.Seq, "seq", 0, "release sequence number (grows with every release)")
	flag.StringVar(&c.Commit, "commit", "", "git commit")
	flag.StringVar(&c.Build, "build", "", "CI run id")
	flag.StringVar(&c.Tests, "tests", "", "test result as reported by CI")
	flag.Parse()
	for _, n := range flag.Args() {
		size, sum, err := release.HashFile(filepath.Join(*dir, n))
		if err != nil {
			fail(err)
		}
		c.Files = append(c.Files, release.FileEntry{Name: n, Size: size, SHA256: sum})
	}
	if err := c.Validate(); err != nil {
		fail(err)
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	f, err := os.OpenFile(filepath.Join(*dir, release.CandidateFile), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		fail(err)
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		fail(err)
	}
	if err := f.Close(); err != nil {
		fail(err)
	}
	fmt.Printf("wrote %s (%d files)\n", filepath.Join(*dir, release.CandidateFile), len(c.Files))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "forge-candidate:", err)
	os.Exit(1)
}
