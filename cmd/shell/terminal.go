package main

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/term"
)

func (s *shell) interactive() error {
	fd := int(os.Stdin.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return err
	}
	defer term.Restore(fd, state)
	restore, err := setupOutput()
	if err != nil {
		return err
	}
	defer restore()
	t := term.NewTerminal(struct {
		io.Reader
		io.Writer
	}{os.Stdin, os.Stdout}, "fs> ")
	if w, h, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 {
		t.SetSize(w, h)
	}
	return s.edit(t)
}

func (s shell) edit(t *term.Terminal) error {
	s.out = t
	t.AutoCompleteCallback = s.complete
	for {
		line, err := t.ReadLine()
		if err == io.EOF {
			fmt.Fprintln(t)
			return nil
		}
		if err != nil {
			return err
		}
		// x/term discards input beyond 4096 runes. Never execute a
		// potentially truncated command, especially a write or removal.
		if utf8.RuneCountInString(line) >= 4096 {
			fmt.Fprintln(t, "Error: interactive commands must be shorter than 4096 characters")
			continue
		}
		if s.execute(line) {
			return nil
		}
	}
}

func (s *shell) complete(line string, pos int, key rune) (string, int, bool) {
	if key != '\t' {
		return "", 0, false
	}
	words, start, _ := lex(line[:pos])
	prefix := ""
	if start != pos {
		prefix = words[len(words)-1]
		words = words[:len(words)-1]
	}
	var matches []string
	if len(words) == 0 {
		for name := range commands {
			if strings.HasPrefix(name, prefix) {
				matches = append(matches, name)
			}
		}
	} else if isPathArg(words) {
		dir, base := path.Split(prefix)
		names, _ := s.disk.List(cmp.Or(dir, "."))
		for _, name := range names {
			if !strings.HasPrefix(name, base) {
				continue
			}
			candidate := dir + name
			_, in, err := s.disk.Stat(candidate)
			if err != nil {
				continue
			}
			if in.IsDir() {
				candidate += "/"
			} else if words[0] == "cd" {
				continue
			}
			matches = append(matches, candidate)
		}
	}
	if len(matches) == 0 {
		return line, pos, true
	}
	slices.Sort(matches)
	result := matches[0]
	if len(matches) > 1 {
		for !strings.HasPrefix(matches[len(matches)-1], result) {
			_, size := utf8.DecodeLastRuneInString(result)
			result = result[:len(result)-size]
		}
		if result == prefix {
			fmt.Fprintln(s.out, strings.Join(matches, "  "))
			return line, pos, true
		}
	}
	var b strings.Builder
	b.WriteString(line[:start])
	for _, r := range result {
		if unicode.IsSpace(r) || strings.ContainsRune("\\'\"", r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	if len(matches) == 1 && !strings.HasSuffix(result, "/") && pos == len(line) {
		b.WriteByte(' ')
	}
	return b.String() + line[pos:], b.Len(), true
}

func isPathArg(words []string) bool {
	switch words[0] {
	case "cp", "mv":
		return len(words) <= 2
	case "chmod":
		return len(words) == 2
	case "rm":
		return len(words) == 1 || (len(words) == 2 && words[1] == "-r")
	case "cd", "ls", "mkdir", "touch", "write", "cat", "stat":
		return len(words) == 1
	}
	return false
}
