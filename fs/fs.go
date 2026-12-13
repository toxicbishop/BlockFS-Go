package fs

import (
	"errors"
	"fmt"
	"os"
)

const (
	SuperBlockIndex = 0
	InodeTableStart = 1
	InodeTableSize  = 5
	DataBlockStart  = InodeTableStart + InodeTableSize
	MaxInodes       = (BlockSize / InodeSize) * InodeTableSize
	MaxFileSize     = DirectBlocks * BlockSize
)

// The tree caches directory links and metadata. File contents stay on disk.
// Each mounted image is intended for a single shell.
type node struct {
	Inode
	id       uint32
	name     string
	parent   *node
	children []*node
}

type FileSystem struct {
	disk   *Disk
	bitmap *Bitmap
	nodes  [MaxInodes]*node
	cwd    *node
}

func newFS(d *Disk) *FileSystem {
	return &FileSystem{disk: d, bitmap: NewBitmap(d.mmap[:NumBlocks/8])}
}

// OpenFS mounts an existing image or exclusively creates a new one.
func OpenFS(path string) (*FileSystem, error) {
	fs, err := MountFS(path)
	if errors.Is(err, os.ErrNotExist) {
		return format(path, os.O_RDWR|os.O_CREATE|os.O_EXCL)
	}
	return fs, err
}

// FormatFS initializes a disk, erasing any previous contents.
func FormatFS(path string) (*FileSystem, error) {
	return format(path, os.O_RDWR|os.O_CREATE)
}

func format(path string, flags int) (*FileSystem, error) {
	d, err := openDisk(path, flags)
	if err != nil {
		return nil, err
	}
	clear(d.mmap)
	fs := newFS(d)
	for i := 0; i <= DataBlockStart; i++ {
		fs.bitmap.mark(i)
	}
	root := &node{}
	root.SetDir(true)
	root.SetPermissions(0755)
	root.Blocks[0] = DataBlockStart
	fs.nodes[0], fs.cwd = root, root
	fs.save(root)
	return fs, nil
}

func MountFS(path string) (*FileSystem, error) {
	d, err := openDisk(path, os.O_RDWR)
	if err != nil {
		return nil, err
	}
	fs := newFS(d)
	if err := fs.load(); err != nil {
		d.Close()
		return nil, fmt.Errorf("invalid virtual disk: %w", err)
	}
	fs.cwd = fs.nodes[0]
	return fs, nil
}

// Only internal, validated block and inode numbers index the mapped image.
func (fs *FileSystem) block(id uint32) []byte {
	return fs.disk.mmap[id*BlockSize : (id+1)*BlockSize]
}

func (fs *FileSystem) record(id uint32) []byte {
	start := InodeTableStart*BlockSize + id*InodeSize
	return fs.disk.mmap[start : start+InodeSize]
}

func (fs *FileSystem) save(n *node) {
	copy(fs.record(n.id), n.Serialize())
}

func (fs *FileSystem) Close() error { return fs.disk.Close() }

// Rebuild the tree from the root, checking for cycles and shared blocks
// before allowing any mutations.
func (fs *FileSystem) load() error {
	used := NewBitmap(make([]byte, NumBlocks/8))
	for i := 0; i < DataBlockStart; i++ {
		used.mark(i)
	}
	if err := fs.loadNode(&node{}, used); err != nil {
		return err
	}
	for i := range NumBlocks {
		if fs.bitmap.IsAllocated(i) != used.IsAllocated(i) {
			return fmt.Errorf("bitmap mismatch at block %d", i)
		}
	}
	for i, n := range fs.nodes {
		if n == nil && DeserializeInode(fs.record(uint32(i))).Mode != 0 {
			return fmt.Errorf("unreachable inode %d", i)
		}
	}
	return nil
}

func (fs *FileSystem) loadNode(n *node, used *Bitmap) error {
	if n.id >= MaxInodes || fs.nodes[n.id] != nil {
		return errors.New("invalid or repeated inode")
	}
	fs.nodes[n.id] = n
	n.Inode = *DeserializeInode(fs.record(n.id))
	if n.Size > MaxFileSize || (n.id == 0 && !n.IsDir()) {
		return fmt.Errorf("bad inode %d", n.id)
	}
	if n.Mode&^0777 != regularMode && n.Mode&^0777 != dirMode {
		return fmt.Errorf("invalid mode at inode %d", n.id)
	}
	count := (int(n.Size) + BlockSize - 1) / BlockSize
	if n.IsDir() {
		count = 1
	}
	for i, b := range n.Blocks {
		if i >= count && b == 0 {
			continue
		}
		if i >= count || b >= NumBlocks || used.IsAllocated(int(b)) {
			return fmt.Errorf("invalid block %d at inode %d", b, n.id)
		}
		used.mark(int(b))
	}
	if !n.IsDir() {
		return nil
	}
	data := fs.block(n.Blocks[0])
	for off := 0; off < BlockSize; off += entrySize {
		e := DeserializeDirEntry(data[off : off+entrySize])
		if e == (DirEntry{}) {
			continue
		}
		if !validName(e.Name) || n.child(e.Name) != nil {
			return errors.New("invalid or duplicate directory entry")
		}
		child := &node{id: e.InodeNum, name: e.Name, parent: n}
		if err := fs.loadNode(child, used); err != nil {
			return err
		}
		n.children = append(n.children, child)
	}
	// Older images left directory sizes at zero.
	size := uint32(len(n.children) * entrySize)
	if n.Size != 0 && n.Size != size {
		return fmt.Errorf("invalid directory size at inode %d", n.id)
	}
	n.Size = size
	return nil
}

// FreeBlocks counts only addressable disk blocks, excluding metadata.
func (fs *FileSystem) FreeBlocks() int {
	return fs.bitmap.freeCount()
}
