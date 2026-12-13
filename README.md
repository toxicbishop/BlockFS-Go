# BlockFS-Go

BlockFS-Go simulates a filesystem inside a 10 MiB memory-mapped disk. The
shell works entirely with virtual paths. It never executes host commands
or changes the host working directory.

## Run the shell

Use Go 1.26.3 or newer from the repository root.

```sh
go run ./cmd/shell
```

The shell opens `virtual_disk.bin` in the launch directory and creates it
only if absent. Use one shell per disk. Each session starts at `/`.
Use a separate directory for the legacy demos, which use incompatible
disk formats and may overwrite a file of the same name.
# BlockFS-Go

BlockFS-Go simulates a filesystem inside a 10 MiB memory-mapped disk. The
shell works entirely with virtual paths. It never executes host commands
or changes the host working directory.

## Run the shell

Use Go 1.26.3 or newer from the repository root.

```sh
go run ./cmd/shell
```

The shell opens `virtual_disk.bin` in the launch directory and creates it
only if absent. Use one shell per disk. Each session starts at `/`.
Use a separate directory for the legacy demos, which use incompatible
disk formats and may overwrite a file of the same name.

## Try it

```text
mkdir "My Documents"
cd My\ Documents
write notes "hello world"
cp notes backup
chmod 400 backup
stat backup
cat backup
pwd
df
exit
```

Start the shell again and run `cat "/My Documents/backup"` to read the
saved copy. Run `rm -r "/My Documents"` from `/` to delete this example.

Paths accept `/`, `.` and `..`. Use single or double quotes around a
name or text containing spaces. A backslash escapes the next character
outside single quotes. Use `write notes ""` to empty a file.

In an interactive terminal, Up and Down recall commands from the current
session. Tab completes a command or a virtual path and shows alternatives
when the prefix is ambiguous. Redirected input reads one command per line
without prompts or interactive editing.

## Commands

| Command | Behavior |
| --- | --- |
| `help` | Show command syntax. |
| `info`, `df` | Show disk geometry or total, used and free blocks. |
| `ls [path]` | List a directory, defaulting to the current one. |
| `mkdir <path>` | Create a directory under an existing parent. |
| `cd <path>`, `pwd` | Change or print the virtual working directory. |
| `touch <path>` | Create a new empty file. Existing names are rejected. |
| `write <path> <text>` | Create a file or replace its contents. |
| `cat <path>` | Display a file. |
| `cp <source> <destination>` | Copy a file to a new name or into a directory. |
| `mv <source> <destination>` | Rename or move a file or directory. |
| `stat <path>` | Show inode number, octal mode, symbolic permissions and size in bytes. |
| `chmod <mode> <path>` | Set permissions using octal digits, e.g. `chmod 600 notes`. |
| `rm [-r] <path>` | Remove a file. Directories require `-r`, which deletes the entire subtree. |
| `exit`, `quit` | Flush and close the disk. |

Copies and moves reject name collisions. Recursive removal checks permissions
before unlinking entries and protects the root, working directory and its
ancestors. The simulated user owns every inode. All nine permission bits
persist, and the owner bits control access. Directory read allows listing,
execute allows traversal, and write plus execute allows changing entries.
New files use mode `644` and directories use `755`.

## Storage and limits

- The disk contains 2,560 blocks of 4 KiB. The bitmap, five inode-table
  blocks and root directory initially occupy seven blocks.
- There are 320 inodes including the root. Each directory holds up to 128
  entries. Each name can contain up to 28 bytes.
- Files use up to ten direct blocks (40 KiB). Interactive commands must
  be shorter than 4,096 characters. Redirected commands use Go's scanner
  limit of approximately 64 KiB per line.
- Mount checks disk size, inode links, block ownership and the allocation
  bitmap. Inconsistent images are rejected and left in place. The simulator
  has no journal or automatic repair.
## Try it

```text
mkdir "My Documents"
cd My\ Documents
write notes "hello world"
cp notes backup
chmod 400 backup
stat backup
cat backup
pwd
df
exit
```

Start the shell again and run `cat "/My Documents/backup"` to read the
saved copy. Run `rm -r "/My Documents"` from `/` to delete this example.

Paths accept `/`, `.` and `..`. Use single or double quotes around a
name or text containing spaces. A backslash escapes the next character
outside single quotes. Use `write notes ""` to empty a file.

In an interactive terminal, Up and Down recall commands from the current
session. Tab completes a command or a virtual path and shows alternatives
when the prefix is ambiguous. Redirected input reads one command per line
without prompts or interactive editing.

## Commands

| Command | Behavior |
| --- | --- |
| `help` | Show command syntax. |
| `info`, `df` | Show disk geometry or total, used and free blocks. |
| `ls [path]` | List a directory, defaulting to the current one. |
| `mkdir <path>` | Create a directory under an existing parent. |
| `cd <path>`, `pwd` | Change or print the virtual working directory. |
| `touch <path>` | Create a new empty file. Existing names are rejected. |
| `write <path> <text>` | Create a file or replace its contents. |
| `cat <path>` | Display a file. |
| `cp <source> <destination>` | Copy a file to a new name or into a directory. |
| `mv <source> <destination>` | Rename or move a file or directory. |
| `stat <path>` | Show inode number, octal mode, symbolic permissions and size in bytes. |
| `chmod <mode> <path>` | Set permissions using octal digits, e.g. `chmod 600 notes`. |
| `rm [-r] <path>` | Remove a file. Directories require `-r`, which deletes the entire subtree. |
| `exit`, `quit` | Flush and close the disk. |

Copies and moves reject name collisions. Recursive removal checks permissions
before unlinking entries and protects the root, working directory and its
ancestors. The simulated user owns every inode. All nine permission bits
persist, and the owner bits control access. Directory read allows listing,
execute allows traversal, and write plus execute allows changing entries.
New files use mode `644` and directories use `755`.

## Storage and limits

- The disk contains 2,560 blocks of 4 KiB. The bitmap, five inode-table
  blocks and root directory initially occupy seven blocks.
- There are 320 inodes including the root. Each directory holds up to 128
  entries. Each name can contain up to 28 bytes.
- Files use up to ten direct blocks (40 KiB). Interactive commands must
  be shorter than 4,096 characters. Redirected commands use Go's scanner
  limit of approximately 64 KiB per line.
- Mount checks disk size, inode links, block ownership and the allocation
  bitmap. Inconsistent images are rejected and left in place. The simulator
  has no journal or automatic repair.

## Verify

```sh
go test ./...
go vet ./...
go build ./cmd/shell
```

Tests use temporary images. See the [enhancement plan](docs/BlockFS-Go-Enhancement-Plan.md)
for the implementation phases and source of the shell ideas.

## Legacy examples

- `example1/` simulates contiguous allocation.
- `example2/` simulates paged allocation.
- `chunks/` demonstrates chunk calculations.
## Verify

```sh
go test ./...
go vet ./...
go build ./cmd/shell
```

Tests use temporary images. See the [enhancement plan](docs/BlockFS-Go-Enhancement-Plan.md)
for the implementation phases and source of the shell ideas.

## Legacy examples

- `example1/` simulates contiguous allocation.
- `example2/` simulates paged allocation.
- `chunks/` demonstrates chunk calculations.

## License

This project is licensed under the [MIT License](LICENSE).
