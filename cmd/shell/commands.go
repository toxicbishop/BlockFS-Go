package main

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"

	"disk/fs"
)

type shell struct {
	disk *fs.FileSystem
	out  io.Writer
}

type command struct {
	usage    string
	min, max int
	run      func(*shell, []string) error
}

var commands = map[string]command{
	"df":    {"df", 0, 0, (*shell).df},
	"cp":    {"cp <source> <destination>", 2, 2, func(s *shell, a []string) error { return s.disk.Copy(a[0], a[1]) }},
	"mv":    {"mv <source> <destination>", 2, 2, func(s *shell, a []string) error { return s.disk.Move(a[0], a[1]) }},
	"stat":  {"stat <path>", 1, 1, (*shell).stat},
	"chmod": {"chmod <octal-mode> <path>", 2, 2, (*shell).chmod},
	"info":  {"info", 0, 0, (*shell).info},
	"ls":    {"ls [path]", 0, 1, (*shell).list},
	"cd":    {"cd <path>", 1, 1, func(s *shell, a []string) error { return s.disk.Cd(a[0]) }},
	"pwd":   {"pwd", 0, 0, func(s *shell, a []string) error { fmt.Fprintln(s.out, s.disk.Pwd()); return nil }},
	"touch": {"touch <path>", 1, 1, func(s *shell, a []string) error { return s.disk.Touch(a[0]) }},
	"write": {"write <path> <text>", 2, 2, func(s *shell, a []string) error { return s.disk.WriteFile(a[0], []byte(a[1])) }},
	"cat":   {"cat <path>", 1, 1, (*shell).cat},
	"mkdir": {"mkdir <path>", 1, 1, func(s *shell, a []string) error { return s.disk.Mkdir(a[0]) }},
	"rm":    {"rm [-r] <path>", 1, 2, (*shell).remove},
	"exit":  {"exit", 0, 0, nil},
	"quit":  {"quit", 0, 0, nil},
}

func init() {
	commands["help"] = command{"help", 0, 0, (*shell).help}
}

var errUsage = errors.New("invalid arguments")

// A nil handler requests a clean exit.
func (s *shell) execute(line string) bool {
	args, _, err := lex(line)
	if err == nil {
		if len(args) == 0 {
			return false
		}
		c, ok := commands[args[0]]
		switch {
		case !ok:
			err = fmt.Errorf("unknown command %q (try help)", args[0])
		case len(args)-1 < c.min || len(args)-1 > c.max:
			err = errUsage
		case c.run == nil:
			return true
		default:
			err = c.run(s, args[1:])
		}
		if err == errUsage {
			err = fmt.Errorf("usage: %s", c.usage)
		}
	}
	if err != nil {
		fmt.Fprintln(s.out, "Error:", err)
	}
	return false
}

func (s *shell) help(_ []string) error {
	for _, name := range slices.Sorted(maps.Keys(commands)) {
		fmt.Fprintln(s.out, commands[name].usage)
	}
	return nil
}

func (s *shell) info(_ []string) error {
	fmt.Fprintf(s.out, "Disk: %s (%d MiB)\nBlock size: %d bytes\n", diskPath, fs.DiskSize>>20, fs.BlockSize)
	return nil
}

func (s *shell) stat(a []string) error {
	id, in, err := s.disk.Stat(a[0])
	if err != nil {
		return err
	}
	fmt.Fprintf(s.out, "Inode: %d  Mode: %03o  %s bytes\n", id, in.Permissions(), in.String())
	return nil
}

func (s *shell) df(_ []string) error {
	free := s.disk.FreeBlocks()
	fmt.Fprintf(s.out, "Blocks (%d bytes): %d total, %d used, %d free\n", fs.BlockSize, fs.NumBlocks, fs.NumBlocks-free, free)
	return nil
}

func (s *shell) chmod(a []string) error {
	mode, err := strconv.ParseUint(a[0], 8, 9)
	if err != nil {
		return errors.New("invalid mode (expected octal 000 to 777)")
	}
	return s.disk.Chmod(a[1], uint16(mode))
}

func (s *shell) cat(a []string) error {
	data, err := s.disk.ReadFile(a[0])
	if err != nil {
		return err
	}
	fmt.Fprintln(s.out, string(data))
	return nil
}

func (s *shell) list(a []string) error {
	p := "."
	if len(a) > 0 {
		p = a[0]
	}
	entries, err := s.disk.List(p)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		fmt.Fprintln(s.out, "(empty)")
	}
	for _, name := range entries {
		fmt.Fprintln(s.out, name)
	}
	return nil
}

func (s *shell) remove(a []string) error {
	recursive := a[0] == "-r"
	if recursive != (len(a) == 2) {
		return errUsage
	}
	return s.disk.Rm(a[len(a)-1], recursive)
}
