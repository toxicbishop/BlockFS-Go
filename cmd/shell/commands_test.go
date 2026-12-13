package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestLex(t *testing.T) {
	for input, want := range map[string][]string{
		" \t ":                       nil,
		"  mkdir\t\"My Documents\" ": {"mkdir", "My Documents"},
		"write a\\ b 'c\\d'":         {"write", "a b", "c\\d"},
		"a\"b\"'c' \"\" \\\"":        {"abc", "", "\""},
	} {
		got, _, err := lex(input)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%q: %q %v", input, got, err)
		}
	}
	for _, input := range []string{"'unfinished", "a\\", "\""} {
		if _, _, err := lex(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}

func TestDispatch(t *testing.T) {
	var out bytes.Buffer
	s := shell{out: &out}
	err := s.run(strings.NewReader("bad\nmkdir a b\nrm -r\nrm x y\nexit now\nhelp\nquit\nbad\n"))
	if err != nil || strings.Count(out.String(), "Error:") != 5 || !strings.Contains(out.String(), "mkdir <path>") {
		t.Fatal(err, out.String())
	}
}

func TestScript(t *testing.T) {
	var out bytes.Buffer
	s := newTestShell(t, &out)
	err := s.run(strings.NewReader(`mkdir "My Documents"
cd My\ Documents
touch empty
write notes "hello world"
cp notes backup
mv backup /saved
chmod 400 /saved
chmod 888 /saved
write /saved blocked
stat /saved
cat /saved
pwd
cd ..
rm -r "My Documents"
ls
df`))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Error: invalid mode", "Error: permission denied", "Mode: 400", "hello world\n/My Documents\nsaved\n", "8 used, 2552 free"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in %q", want, out.String())
		}
	}
	if strings.Count(out.String(), "Error:") != 2 {
		t.Fatal(out.String())
	}
}
