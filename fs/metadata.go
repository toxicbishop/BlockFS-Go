package fs

import (
	"errors"
	"path"
)

const (
	read   = 0400
	write  = 0200
	search = 0100
)

var errDenied = errors.New("permission denied")

// There is one simulated user, the owner of every inode.
func (n *node) allows(bits uint16) bool { return n.Permissions()&bits == bits }

func (fs *FileSystem) Stat(p string) (uint32, Inode, error) {
	n, err := fs.resolve(p)
	if err != nil {
		return 0, Inode{}, err
	}
	return n.id, n.Inode, nil
}

func (fs *FileSystem) Chmod(p string, mode uint16) error {
	if mode > 0777 {
		return errors.New("invalid permission mode")
	}
	n, err := fs.resolve(p)
	if err != nil {
		return err
	}
	n.SetPermissions(mode)
	fs.save(n)
	return nil
}

// A destination directory means to keep the original basename inside it.
func (fs *FileSystem) destination(name, dst string) (string, error) {
	d, err := fs.resolve(dst)
	if err == errMissing {
		return dst, nil
	}
	if err != nil {
		return "", err
	}
	if !d.IsDir() {
		return "", errExists
	}
	return dst + "/" + name, nil
}

func (fs *FileSystem) Copy(src, dst string) error {
	data, err := fs.ReadFile(src)
	if err != nil {
		return err
	}
	dst, err = fs.destination(path.Base(src), dst)
	if err != nil {
		return err
	}
	return fs.create(dst, false, data)
}

func (fs *FileSystem) Move(src, dst string) error {
	n, err := fs.resolve(src)
	if err != nil {
		return err
	}
	if n.parent == nil || !validName(path.Base(src)) {
		return errors.New("cannot move root, . or ..")
	}
	if !n.parent.allows(write | search) {
		return errDenied
	}
	dst, err = fs.destination(n.name, dst)
	if err != nil {
		return err
	}
	parent, name, err := fs.parent(dst)
	if err != nil {
		return err
	}
	if n.contains(parent) {
		return errors.New("cannot move a directory into itself")
	}
	if parent.child(name) != nil {
		return errExists
	}
	if parent != n.parent {
		if len(parent.children) >= BlockSize/entrySize {
			return errFull
		}
		fs.unlink(n)
		n.parent = parent
		parent.children = append(parent.children, n)
	}
	n.name = name
	fs.saveDir(parent)
	return nil
}
