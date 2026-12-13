package fs

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestRemount(t *testing.T) {
	p := filepath.Join(t.TempDir(), "disk")
	fs, err := OpenFS(p)
	check(t, err)
	check(t, fs.Mkdir("docs"))
	check(t, fs.Cd("docs"))
	content := bytes.Repeat([]byte("abc\x00"), 2500)
	check(t, fs.WriteFile("original", content))
	check(t, fs.Copy("original", "/copied"))
	check(t, fs.Move("/copied", "renamed"))
	check(t, fs.Chmod("renamed", 0))
	check(t, fs.Rm("original", false))
	free := fs.FreeBlocks()
	check(t, fs.Close())

	fs, err = OpenFS(p)
	check(t, err)
	if fs.Pwd() != "/" || fs.FreeBlocks() != free {
		t.Fatal("bad initial state")
	}
	if _, err := fs.ReadFile("docs/renamed"); err != errDenied {
		t.Fatal(err)
	}
	check(t, fs.Chmod("docs/renamed", 0600))
	data, err := fs.ReadFile("docs/renamed")
	check(t, err)
	if !bytes.Equal(content, data) {
		t.Fatal("changed after remount")
	}
	check(t, fs.Rm("docs", true))
	check(t, fs.Close())

	fs, err = MountFS(p)
	check(t, err)
	if len(fs.Ls()) != 0 || fs.FreeBlocks() != NumBlocks-DataBlockStart-1 {
		t.Fatal("leak after removal")
	}
	check(t, fs.Close())
}

func TestFullDisk(t *testing.T) {
	fs := testFS(t)
	initial := fs.FreeBlocks()
	check(t, fs.Mkdir("a"))
	check(t, fs.Mkdir("b"))
	data := bytes.Repeat([]byte("x"), MaxFileSize)
	for i := range 255 {
		dir := "a"
		if i >= 128 {
			dir = "b"
		}
		size := MaxFileSize
		if i == 254 {
			size -= BlockSize
		}
		check(t, fs.WriteFile(fmt.Sprintf("%s/%d", dir, i), data[:size]))
	}
	if fs.Mkdir("a/full") != errFull {
		t.Fatal("directory capacity exceeded")
	}
	check(t, fs.WriteFile("old", []byte("keep")))
	if fs.FreeBlocks() != 1 {
		t.Fatal(fs.FreeBlocks())
	}
	if fs.WriteFile("old", data) == nil || fs.WriteFile("new", data) == nil {
		t.Fatal("overcommitted disk")
	}
	got, err := fs.ReadFile("old")
	check(t, err)
	if string(got) != "keep" || fs.FreeBlocks() != 1 {
		t.Fatal("failed write lost data or space")
	}
	check(t, fs.WriteFile("new", []byte("last block")))
	if fs.FreeBlocks() != 0 || fs.Mkdir("extra") == nil {
		t.Fatal("invalid allocation at capacity")
	}
	check(t, fs.WriteFile("old", []byte("fits")))
	check(t, fs.Rm("a", true))
	check(t, fs.Rm("b", true))
	check(t, fs.Rm("old", false))
	check(t, fs.Rm("new", false))
	if fs.FreeBlocks() != initial {
		t.Fatal(fs.FreeBlocks())
	}
	check(t, fs.Mkdir("fresh"))
	names, err := fs.List("fresh")
	check(t, err)
	if len(names) != 0 {
		t.Fatal("stale entries", names)
	}
	check(t, newFS(fs.disk).load())
}

func TestBadImage(t *testing.T) {
	for name, damage := range map[string]func(*FileSystem){
		"bad pointer":  func(fs *FileSystem) { fs.cwd.Blocks[0] = NumBlocks; fs.save(fs.cwd) },
		"bitmap":       func(fs *FileSystem) { fs.bitmap.Free(DataBlockStart) },
		"cycle":        func(fs *FileSystem) { copy(fs.block(DataBlockStart), SerializeDirEntry(DirEntry{0, "loop"})) },
		"shared block": func(fs *FileSystem) { n := fs.nodes[1]; n.Blocks[0] = DataBlockStart; fs.save(n) },
	} {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "disk")
			fs, err := FormatFS(p)
			check(t, err)
			check(t, fs.Mkdir("dir"))
			damage(fs)
			check(t, fs.Close())
			if fs, err := OpenFS(p); err == nil {
				fs.Close()
				t.Fatal("mounted corrupt disk")
			}
		})
	}
	p := filepath.Join(t.TempDir(), "short")
	check(t, os.WriteFile(p, []byte("short"), 0600))
	if fs, err := OpenFS(p); err == nil {
		fs.Close()
		t.Fatal("accepted short disk")
	}
	data, err := os.ReadFile(p)
	check(t, err)
	if string(data) != "short" {
		t.Fatal("modified short disk")
	}
}

func TestLegacyDirectory(t *testing.T) {
	p := filepath.Join(t.TempDir(), "disk")
	fs, err := FormatFS(p)
	check(t, err)
	check(t, fs.Mkdir("legacy"))
	fs.cwd.Size = 0
	fs.save(fs.cwd)
	check(t, fs.Close())
	fs, err = MountFS(p)
	check(t, err)
	check(t, fs.Cd("legacy"))
	check(t, fs.Close())
}
