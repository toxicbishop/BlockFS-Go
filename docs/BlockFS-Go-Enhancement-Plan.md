# BlockFS-Go Enhancement Plan

## Objective

Improve **BlockFS-Go** by adopting selected command-line features from
**Shell-using-GO**, while keeping BlockFS-Go focused on its primary
purpose: simulating a filesystem on a virtual disk.

The goal is to create a more capable and user-friendly filesystem shell
without turning it into a general-purpose operating-system shell.

Repositories: -
[Shell-using-GO](https://github.com/toxicbishop/Shell-using-GO) -
[BlockFS-Go](https://github.com/toxicbishop/BlockFS-Go)

------------------------------------------------------------------------

## 1. Features to Borrow from Shell-using-GO

### 1.1 Better Command Parser --- High Priority

BlockFS-Go currently parses input using:

``` go
args := strings.Split(input, " ")
```

This causes problems when filenames or directory names contain spaces.
For example:

``` text
mkdir My Documents
```

The parser treats `My` and `Documents` as separate arguments.

**Planned improvement:** implement a lexer/parser that supports quoted
arguments, escaping, and spaces inside names.

Expected usage:

``` text
mkdir "My Documents"
ls
rm "My Documents"
```

The lexer in Shell-using-GO is a useful reference for handling quotes
and escape characters.

### 1.2 Command Registry --- High Priority

Shell-using-GO uses a map to associate command names with handler
functions. BlockFS-Go can use a similar design.

Example:

``` go
type CommandHandler func([]string, *fs.FileSystem)

var commands = map[string]CommandHandler{
    "ls":    handleLs,
    "mkdir": handleMkdir,
    "rm":    handleRm,
    "info":  handleInfo,
    "help":  handleHelp,
}
```

Benefits: - Cleaner command dispatching. - Easier to add new commands. -
Less repetitive `switch` logic. - Better separation between the CLI and
filesystem implementation.

### 1.3 Command History --- High Priority

Allow users to navigate previously entered commands using the Up and
Down arrow keys.

Example session:

``` text
fs> mkdir Documents
fs> mkdir Projects
fs> ls
```

Pressing the Up arrow should retrieve the previous command. History can
initially be kept in memory; persistent history can be considered later.

### 1.4 Tab Autocompletion --- High Priority

Add completion for: - Filesystem commands. - Existing directory names. -
Existing file names.

For example, typing `mk` and pressing Tab could complete it to `mkdir`.

Path and name completion should use entries from the virtual filesystem,
not the host operating system.

### 1.5 Better Error Handling --- High Priority

Use clear, consistent errors for common filesystem conditions.

Examples:

``` text
Error: directory already exists
Error: no such file or directory
Error: insufficient disk space
Error: permission denied
```

Whenever possible, errors should be detected and returned by the
filesystem layer. The CLI should display them in a readable format.

------------------------------------------------------------------------

## 2. Additional Filesystem Commands

These features go beyond the shell project and would make BlockFS-Go
more useful as a filesystem simulator.

  Command   Purpose
  --------- --------------------------------------
  `touch`   Create an empty file
  `write`   Write content into a file
  `cat`     Read and display file contents
  `cd`      Navigate between virtual directories
  `pwd`     Display the current virtual path
  `cp`      Copy files
  `mv`      Move or rename files
  `stat`    Display inode and file metadata
  `df`      Display disk usage and free blocks
  `chmod`   Change Unix-style permissions

### Important Existing Limitation

The current `Ls()`, `Mkdir()`, and `Rm()` implementations primarily
operate on the root directory. A valuable improvement is to implement
proper nested-directory traversal and maintain a current working
directory.

This should be addressed before relying on commands such as `cd`, `pwd`,
and recursive operations.

------------------------------------------------------------------------

## 3. Features Not to Copy Directly

BlockFS-Go should work with its own simulated disk. It should not
accidentally operate on the host operating system's files.

  -----------------------------------------------------------------------
  Shell-using-GO feature              Recommendation for BlockFS-Go
  ----------------------------------- -----------------------------------
  External OS command execution       Do not add by default

  OS-level `cd`                       Implement virtual filesystem `cd`

  OS-level pipes                      Optional advanced feature

  OS-level output redirection         If added, redirect within the
                                      virtual filesystem

  Command parsing                     Adopt and adapt

  Command registry                    Adopt

  Command history                     Adopt

  Tab autocompletion                  Adopt
  -----------------------------------------------------------------------

The boundary between the host operating system and the simulated
filesystem should remain clear.

------------------------------------------------------------------------

## 4. Development Roadmap

### Phase 1 --- Improve the CLI

-   [ ] Implement a command lexer/parser.
-   [ ] Support quoted names and escaped characters.
-   [ ] Introduce a command registry.
-   [ ] Add a `help` command.
-   [ ] Standardize command validation and error messages.

**Completion goal:** the CLI should parse commands reliably and be easy
to extend.

### Phase 2 --- Make It a More Usable Filesystem

-   [ ] Implement file creation.
-   [ ] Implement file writing and reading.
-   [ ] Support nested directories.
-   [ ] Implement virtual `cd`.
-   [ ] Implement virtual `pwd`.
-   [ ] Ensure directory operations work with paths, not only root
    entries.

**Completion goal:** users should be able to create, navigate, read, and
modify files and directories in the virtual filesystem.

### Phase 3 --- Improve the Shell Experience

-   [ ] Add command history.
-   [ ] Add Up/Down arrow navigation.
-   [ ] Add command autocompletion.
-   [ ] Add file and directory name completion.
-   [ ] Implement copy and move operations.
-   [ ] Add file metadata display and permission management.

**Completion goal:** make the interactive shell convenient and intuitive
to use.

### Phase 4 --- Demonstrate Advanced OS Concepts

-   [ ] Add disk usage reporting.
-   [ ] Improve block allocation and reuse.
-   [ ] Implement safe recursive directory operations.
-   [ ] Add persistence and remount tests.
-   [ ] Add file integrity and error-recovery tests.

**Completion goal:** strengthen the filesystem's correctness,
reliability, and demonstration of operating-system concepts.

------------------------------------------------------------------------

## 5. Recommended Implementation Priorities

For the best balance between effort and technical value, implement these
first:

1.  Command lexer/parser.
2.  Command registry.
3.  Nested directory support.
4.  File creation, reading, and writing.
5.  Command history.
6.  Tab autocompletion.
7.  File metadata and permissions.
8.  Disk usage reporting and persistence tests.

Do not add every feature at once. Complete and test each phase before
moving to the next.

------------------------------------------------------------------------

## 6. Technical Value for a Resume and Interviews

These improvements create two strong technical dimensions to explain.

### Operating Systems Concepts

-   Inodes and file metadata.
-   Block allocation and free-space bitmaps.
-   Memory-mapped or disk-backed persistence.
-   Directory structures and path traversal.
-   Unix-style permissions.
-   File-system consistency and persistence testing.

### Go Programming Concepts

-   Lexical analysis and command parsing.
-   Function maps and command dispatching.
-   Modular package design.
-   Error handling.
-   Interactive CLI development.
-   Testing and maintainable code structure.

### Suggested Project Description (After Implementing and Testing the Features)

**BlockFS-Go --- Virtual Filesystem Simulation in Go**

Developed a virtual filesystem simulator in Go featuring disk-backed
persistence, inode-based metadata, bitmap-based block allocation, and
hierarchical directory management. Enhanced the interactive CLI with
structured command parsing, command dispatching, file operations,
navigation, history, and autocompletion.

Only include features in the final project description once they have
actually been implemented and tested.

------------------------------------------------------------------------

## 7. Final Recommendation

Keep BlockFS-Go focused on filesystem simulation. Borrow the strongest
CLI ideas from Shell-using-GO, but adapt them to operate entirely within
the virtual filesystem.

The most valuable combination is:

-   Reliable command parsing.
-   A modular command registry.
-   Proper nested directories.
-   File read/write operations.
-   Command history and autocompletion.
-   Robust filesystem errors and persistence tests.

This will make the project more practical to demonstrate and give you
meaningful implementation details to discuss in technical interviews.
