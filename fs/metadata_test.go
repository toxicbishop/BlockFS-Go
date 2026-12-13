package fs

import "testing"

func TestCopyMove(t *testing.T) {
	fs := testFS(t)
	check(t, fs.Mkdir("a"))
	check(t, fs.Mkdir("b"))
	check(t, fs.WriteFile("a/f", []byte("original")))
	check(t, fs.Copy("a/f", "b"))
	check(t, fs.WriteFile("a/f", nil))
	check(t, fs.Cd("a"))
	check(t, fs.Move("/a", "../b"))
	if fs.Pwd() != "/b/a" {
		t.Fatal(fs.Pwd())
	}
	if fs.Move("/b", "/b/a/c") == nil {
		t.Fatal("allowed cycle")
	}
	if fs.Copy("f", "../f") == nil || fs.Move("f", "../f") == nil {
		t.Fatal("allowed overwrite")
	}
	check(t, fs.Move("../f", "renamed"))
	data, err := fs.ReadFile("renamed")
	check(t, err)
	if string(data) != "original" {
		t.Fatal(string(data))
	}
}

func TestPermissions(t *testing.T) {
	fs := testFS(t)
	check(t, fs.Mkdir("d"))
	check(t, fs.WriteFile("d/file", []byte("secret")))
	check(t, fs.Chmod("d/file", 0))
	check(t, fs.Touch("d/other"))
	if _, err := fs.ReadFile("d/file"); err != errDenied {
		t.Fatal(err)
	}
	if fs.WriteFile("d/file", nil) != errDenied || fs.Copy("d/file", "copy") != errDenied {
		t.Fatal("file permissions bypassed")
	}
	check(t, fs.Chmod("d", 0500))
	if fs.Touch("d/x") != errDenied || fs.Move("d/file", "file") != errDenied || fs.Rm("d", true) != errDenied {
		t.Fatal("directory permissions bypassed")
	}
	check(t, fs.Chmod("d", 0))
	if _, err := fs.List("d"); err != errDenied {
		t.Fatal(err)
	}
	if fs.Cd("d") != errDenied || fs.Chmod("d/file", 0600) != errDenied {
		t.Fatal("traversal allowed")
	}
	check(t, fs.Chmod("d", 0700))
	check(t, fs.Chmod("d/file", 0400))
	data, err := fs.ReadFile("d/file")
	check(t, err)
	if string(data) != "secret" {
		t.Fatal("lost original data")
	}
}
