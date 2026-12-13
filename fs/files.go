package fs

import "errors"

func (fs *FileSystem) Touch(p string) error {
	return fs.create(p, false, nil)
}

func (fs *FileSystem) WriteFile(p string, data []byte) error {
	n, err := fs.resolve(p)
	if err == errMissing {
		return fs.create(p, false, data)
	}
	if err != nil {
		return err
	}
	if n.IsDir() {
		return errIsDir
	}
	if !n.allows(write) {
		return errDenied
	}
	return fs.replace(n, data)
}

// Reserve growth before changing any existing bytes. On failure the old
// inode and contents remain intact, including when the disk is full.
func (fs *FileSystem) replace(n *node, data []byte) error {
	if len(data) > MaxFileSize {
		return errors.New("file too large (maximum 40960 bytes)")
	}
	count := (len(data) + BlockSize - 1) / BlockSize
	old := (int(n.Size) + BlockSize - 1) / BlockSize
	blocks := n.Blocks
	for i := old; i < count; i++ {
		b, err := fs.bitmap.Allocate()
		if err != nil {
			for _, allocated := range blocks[old:i] {
				fs.bitmap.Free(int(allocated))
			}
			return err
		}
		blocks[i] = uint32(b)
	}
	for i, b := range blocks[:count] {
		block := fs.block(b)
		copied := copy(block, data[i*BlockSize:])
		clear(block[copied:])
	}
	for i := count; i < old; i++ {
		fs.bitmap.Free(int(blocks[i]))
		blocks[i] = 0
	}
	n.Size = uint32(len(data))
	n.Blocks = blocks
	fs.save(n)
	return nil
}

func (fs *FileSystem) ReadFile(p string) ([]byte, error) {
	n, err := fs.resolve(p)
	if err != nil {
		return nil, err
	}
	if n.IsDir() {
		return nil, errIsDir
	}
	if !n.allows(read) {
		return nil, errDenied
	}
	data := make([]byte, n.Size)
	for i, b := range n.Blocks {
		if b == 0 {
			break
		}
		copy(data[i*BlockSize:], fs.block(b))
	}
	return data, nil
}
