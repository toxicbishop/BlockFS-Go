# BlockFS-Go enhancement plan

All four phases are complete. The shell interprets commands against the
virtual disk. It never launches external programs, changes the host working
directory, or interprets pipes and redirection operators.

See the [README](../README.md) for setup, command syntax and storage limits.

## Phase 1. Parse and dispatch commands

The [lexer](../cmd/shell/lexer.go) handles quotes, backslash escapes and
empty arguments. For example, these commands create a directory with a
space in its name, write a file inside it and then empty the file.

```text
mkdir "My Documents"
write My\ Documents/notes "first draft"
write "My Documents/notes" ""
```

The [command registry](../cmd/shell/commands.go) defines each command's
usage, argument count and handler. The shell uses the same registry to
display `help` and validate input. The filesystem returns errors such as
`permission denied`, which the shell displays with an `Error:` prefix.

## Phase 2. Navigate directories and store files

[Path resolution](../fs/paths.go) starts at the root for absolute paths
and at the current virtual directory for relative paths. It checks each
component in order. For example, `cd missing/..` fails if `missing` does
not exist. Each new session starts at `/`.

[File operations](../fs/files.go) use the inode's size and direct block
pointers. `touch` creates an empty file without allocating a data block.
`write` creates or replaces a file, and `cat` reads its contents. Shortening
a file releases the unused blocks.

## Phase 3. Add interactive editing and manage permissions

The [terminal editor](../cmd/shell/terminal.go) uses `golang.org/x/term`
for in-memory history. Up and Down recall commands from the current
session. Tab completes commands from the registry and paths from virtual
directory entries. Completion escapes spaces so the lexer reads the
completed path as one argument.

[Metadata and file operations](../fs/metadata.go) implement `stat`, `chmod`,
`cp` and `mv`. The simulated user owns all entries. All nine permission bits
persist, and the owner bits determine access. Copies have independent data.
Moves preserve the inode and reject attempts to move a directory into its
own subtree. Both operations reject destination name collisions.

## Phase 4. Track disk usage and protect stored data

- `df` counts free blocks using the [allocation bitmap](../fs/bitmap.go).
  A new disk uses seven blocks for the bitmap, inode table and root directory.
- A growing file reserves all additional blocks before changing its contents.
  If the disk fills up, the write releases those reservations and leaves the
  original file intact.
- `rm -r` checks permissions throughout the subtree before unlinking it.
  It protects the root, current directory and its ancestors.
- [Mounting a disk](../fs/fs.go) rebuilds the directory tree and validates
  inode references, block ownership and bitmap consistency. The shell
  rejects inconsistent images without reformatting them. It does not
  provide journaling or automatic repair.

## Verification

Run the suite from the repository root. Filesystem tests use temporary
disk images.

```sh
go test ./...
```

| Phase | Tests |
| --- | --- |
| 1 | [Quoting, dispatch and scripted commands](../cmd/shell/commands_test.go) |
| 2 | [Nested paths, invalid names and multi-block writes](../fs/fs_test.go) |
| 3 | [History and completion](../cmd/shell/terminal_test.go), [copies, moves and permissions](../fs/metadata_test.go) |
| 4 | [Remounts, full disks, block reuse, legacy directories and damaged images](../fs/persistence_test.go) |
