package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"disk/fs"

	"golang.org/x/term"
)

const diskPath = "virtual_disk.bin"

func main() {
	disk, err := fs.OpenFS(diskPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to initialize FS:", err)
		os.Exit(1)
	}
	s := shell{disk, os.Stdout}
	if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
		err = s.interactive()
	} else {
		err = s.run(os.Stdin)
	}
	if closeErr := disk.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func (s *shell) run(in io.Reader) error {
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		if s.execute(scanner.Text()) {
			return nil
		}
	}
	return scanner.Err()
}
