package fs

import (
	"bytes"
	"path/filepath"
	"slices"
	"testing"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func testFS(t *testing.T) *FileSystem {
	t.Helper()
	fs, err := FormatFS(filepath.Join(t.TempDir(), "disk"))
	check(t, err)
	t.Cleanup(func() { check(t, fs.Close()) })
	return fs
}

func TestPaths(t *testing.T) {
	fs := testFS(t)
	check(t, fs.Mkdir("My Documents"))
	check(t, fs.Mkdir("My Documents/sub/"))
	check(t, fs.Cd("/My Documents//./sub"))
	if fs.Pwd() != "/My Documents/sub" {
		t.Fatal(fs.Pwd())
	}
	check(t, fs.Touch("../a"))
	check(t, fs.Touch("a"))
	if !slices.Equal(fs.Ls(), []string{"a"}) {
		t.Fatal(fs.Ls())
	}
	for _, err := range []error{
		fs.Cd("a/.."), fs.Cd("missing/.."), fs.Mkdir("a"), fs.Mkdir("missing/x"),
		fs.Mkdir("a/child"), fs.Touch("."), fs.Touch(".."), fs.Touch(""), fs.Touch("a\x00b"),
		fs.Touch("01234567890123456789012345678"), fs.Rm("..", true), fs.Rm("/", true),
		fs.WriteFile(".", nil), fs.Cd("a"), fs.Rm("/My Documents", true),
	} {
		if err == nil {
			t.Fatal("invalid operation succeeded")
		}
	}
	check(t, fs.Cd("../../.."))
	if fs.Pwd() != "/" {
		t.Fatal(fs.Pwd())
	}
	check(t, fs.Rm("My Documents/sub/a", false))
	check(t, fs.Rm("My Documents/sub", true))
	names, err := fs.List("My Documents")
	check(t, err)
	if !slices.Equal(names, []string{"a"}) {
		t.Fatal(names)
	}
}

func TestWrite(t *testing.T) {
	fs := testFS(t)
	for _, size := range []int{1, BlockSize, MaxFileSize, BlockSize + 1, 0, 7} {
		data := bytes.Repeat([]byte{byte(size + 1)}, size)
		check(t, fs.WriteFile("f", data))
		if fs.WriteFile("f", make([]byte, MaxFileSize+1)) == nil {
			t.Fatal("oversize write succeeded")
		}
		got, err := fs.ReadFile("./f")
		check(t, err)
		if !bytes.Equal(data, got) {
			t.Fatal("bad read at size", size)
		}
	}
}
