package fs

import (
	"errors"
	"path"
	"slices"
	"strings"
)

var (
	errMissing = errors.New("no such file or directory")
	errNotDir  = errors.New("not a directory")
	errIsDir   = errors.New("is a directory")
	errExists  = errors.New("file or directory already exists")
	errFull    = errors.New("directory full")
)

func validName(name string) bool {
	return name != "" && name != "." && name != ".." && len(name) <= MaxNameSize && !strings.ContainsAny(name, "/\x00")
}

func (n *node) child(name string) *node {
	for _, c := range n.children {
		if c.name == name {
			return c
		}
	}
	return nil
}

// Walk components in order. Cleaning first would let "missing/.." succeed.
func (fs *FileSystem) resolve(p string) (*node, error) {
	if p == "" {
		return nil, errMissing
	}
	n := fs.cwd
	if strings.HasPrefix(p, "/") {
		n = fs.nodes[0]
	}
	for part := range strings.SplitSeq(p, "/") {
		if !n.IsDir() {
			return nil, errNotDir
		}
		if part != "" && part != "." && !n.allows(search) {
			return nil, errDenied
		}
		switch part {
		case "", ".":
		case "..":
			if n.parent != nil {
				n = n.parent
			}
		default:
			n = n.child(part)
			if n == nil {
				return nil, errMissing
			}
		}
	}
	return n, nil
}

func (fs *FileSystem) parent(p string) (*node, string, error) {
	dir, name := path.Split(p)
	if !validName(name) {
		return nil, "", errors.New("invalid name (expected 1 to 28 bytes, excluding . and ..)")
	}
	if dir == "" {
		dir = "."
	}
	n, err := fs.resolve(dir)
	if err != nil {
		return nil, "", err
	}
	if !n.allows(write | search) {
		return nil, "", errDenied
	}
	return n, name, nil
}

func (fs *FileSystem) Cd(p string) error {
	n, err := fs.resolve(p)
	if err != nil {
		return err
	}
	if !n.IsDir() {
		return errNotDir
	}
	if !n.allows(search) {
		return errDenied
	}
	fs.cwd = n
	return nil
}

func (fs *FileSystem) Pwd() string {
	var parts []string
	for n := fs.cwd; n.parent != nil; n = n.parent {
		parts = append(parts, n.name)
	}
	slices.Reverse(parts)
	return "/" + strings.Join(parts, "/")
}

// Ls preserves the original API. List also reports lookup errors.
func (fs *FileSystem) Ls() []string {
	names, _ := fs.List(".")
	return names
}

func (fs *FileSystem) List(p string) ([]string, error) {
	n, err := fs.resolve(p)
	if err != nil {
		return nil, err
	}
	if !n.IsDir() {
		return nil, errNotDir
	}
	if !n.allows(read) {
		return nil, errDenied
	}
	names := make([]string, 0, len(n.children))
	for _, child := range n.children {
		names = append(names, child.name)
	}
	return names, nil
}

func (fs *FileSystem) saveDir(n *node) {
	data := fs.block(n.Blocks[0])
	clear(data)
	for i, c := range n.children {
		copy(data[i*entrySize:], SerializeDirEntry(DirEntry{c.id, c.name}))
	}
	n.Size = uint32(len(n.children) * entrySize)
	fs.save(n)
}

func (fs *FileSystem) Mkdir(p string) error {
	return fs.create(strings.TrimRight(p, "/"), true, nil)
}

func (fs *FileSystem) create(p string, dir bool, data []byte) error {
	parent, name, err := fs.parent(p)
	if err != nil {
		return err
	}
	if parent.child(name) != nil {
		return errExists
	}
	if len(parent.children) >= BlockSize/entrySize {
		return errFull
	}
	id := slices.Index(fs.nodes[:], nil)
	if id < 0 {
		return errors.New("no free inodes")
	}
	n := &node{id: uint32(id), name: name, parent: parent}
	if dir {
		n.SetDir(true)
		n.SetPermissions(0755)
		b, err := fs.bitmap.Allocate()
		if err != nil {
			return err
		}
		n.Blocks[0] = uint32(b)
		fs.saveDir(n)
	} else {
		n.Mode = regularMode | 0644
		if err := fs.replace(n, data); err != nil {
			return err
		}
	}
	fs.nodes[id] = n
	parent.children = append(parent.children, n)
	fs.saveDir(parent)
	return nil
}

func (n *node) contains(other *node) bool {
	for ; other != nil; other = other.parent {
		if other == n {
			return true
		}
	}
	return false
}

func (fs *FileSystem) unlink(n *node) {
	parent := n.parent
	i := slices.Index(parent.children, n)
	parent.children = slices.Delete(parent.children, i, i+1)
	fs.saveDir(parent)
}

func (fs *FileSystem) Rm(p string, recursive bool) error {
	n, err := fs.resolve(p)
	if err != nil {
		return err
	}
	if n.contains(fs.cwd) || !validName(path.Base(p)) {
		return errors.New("cannot remove root, current directory, ancestors, . or ..")
	}
	if n.IsDir() && !recursive {
		return errors.New("is a directory (use -r to remove)")
	}
	if !n.parent.allows(write|search) || !n.removable() {
		return errDenied
	}
	fs.unlink(n)
	fs.release(n)
	return nil
}

// Check the entire subtree before unlinking anything.
func (n *node) removable() bool {
	if len(n.children) > 0 && !n.allows(read|write|search) {
		return false
	}
	for _, child := range n.children {
		if !child.removable() {
			return false
		}
	}
	return true
}

func (fs *FileSystem) release(n *node) {
	for _, c := range n.children {
		fs.release(c)
	}
	for _, b := range n.Blocks {
		if b != 0 {
			fs.bitmap.Free(int(b))
		}
	}
	clear(fs.record(n.id))
	fs.nodes[n.id] = nil
}
