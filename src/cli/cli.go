package cli

import (
	"fmt"
	"io"
)

const page = `NAME
    tacet - changes a .env file without ever showing a value

SYNOPSIS
    tacet read <path>
    tacet set <path> <KEY> [--overwrite] [--empty]
    tacet remove <path> <KEY>
    tacet copy <from> <to> <KEY> [--overwrite]
    tacet --version
    tacet help

DESCRIPTION
    read lists the keys as KEY=*** with a value and KEY= without one,
    then the keys that <path>.template has and the file has not. A
    path alone does the same.

    set adds a key. It takes the value from standard input, or from a
    hidden prompt at a terminal, and never as an argument. The file
    is made when there is none.

    remove deletes a key and every line of its value.

    copy writes a key's value from one file into another.

    A file is read as the --env-file of Deno and Node.js reads it.
    Only the lines of the one key change.

OPTIONS
    --overwrite
        Let set or copy replace a key that is there already.

    --empty
        Let set write the key with no value.

    --version, -v
        Print the version tacet was built at, such as v0.1.4, or
        (devel) for a build outside a release.

    help, --help, -h
        Print this page.

EXIT STATUS
    0    done
    1    refused or failed, for the reason on stderr
`

// Run answers one command line.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--version" || args[0] == "-v") {
		fmt.Fprintln(stdout, "tacet "+version())
		return 0
	}
	if len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(stdout, page)
		return 0
	}
	fmt.Fprint(stderr, "tacet: this command is not built yet\nnext: wait for the first release\n")
	return 1
}
