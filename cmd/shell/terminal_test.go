package main

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"disk/fs"
	"golang.org/x/term"
)

func newTestShell(t *testing.T, out io.Writer) shell {
	t.Helper()
	disk, err := fs.FormatFS(filepath.Join(t.TempDir(), "test.bin"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := disk.Close(); err != nil {
			t.Error(err)
		}
	})
	return shell{disk, out}
}

func TestCompletion(t *testing.T) {
	s := newTestShell(t, io.Discard)
	s.execute("mkdir 'My Documents'")
	s.execute("touch 'My Documents/a file'")
	s.execute("touch 'My Documents/é'")
	for line, want := range map[string]string{
		"mk":                         "mkdir ",
		"cd \"My":                    "cd My\\ Documents/",
		"cat My\\ Documents/a":       "cat My\\ Documents/a\\ file ",
		"chmod 600 '/My Documents/é": "chmod 600 /My\\ Documents/é ",
		"write x My":                 "write x My",
		"cat /nonexistent":           "cat /nonexistent",
	} {
		result, pos, ok := s.complete(line, len(line), '\t')
		if !ok || result != want || pos != len(want) {
			t.Errorf("%q -> %q %d %v", line, result, pos, ok)
		}
	}
}

func TestInteractiveHistory(t *testing.T) {
	var out bytes.Buffer
	s := newTestShell(t, &out)
	keys := "mk\tone\rpwd\r\x1b[A\x1b[A\x1b[B\rcd o\t\rpwd\rexit\r"
	terminal := term.NewTerminal(struct {
		io.Reader
		io.Writer
	}{strings.NewReader(keys), &out}, "fs> ")
	if err := s.edit(terminal); err != nil {
		t.Fatal(err)
	}
	if s.disk.Pwd() != "/one" || terminal.History.At(3) != "pwd" || strings.Contains(out.String(), "Error:") {
		t.Fatal(out.String())
	}
}
