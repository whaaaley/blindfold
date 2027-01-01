package cli

import (
	"fmt"
	"io"

	"github.com/whaaaley/blindfold/src/envfile"
)

const page = `NAME
    blindfold - changes a .env file without ever showing a value

SYNOPSIS
    blindfold read <path>
    blindfold set <path> <KEY> [--overwrite] [--empty]
    blindfold remove <path> <KEY>
    blindfold copy <from> <to> <KEY> [--overwrite]
    blindfold --version
    blindfold help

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
        Print the version blindfold was built at, such as v0.1.4, or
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
		fmt.Fprintln(stdout, "blindfold "+version())
		return 0
	}
	if len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(stdout, page)
		return 0
	}
	out, told, problem := answer(args, stdin, stderr)
	if problem != nil {
		fmt.Fprintf(stderr, "blindfold: %s\nnext: %s\n", problem.Reason, problem.Next)
		return 1
	}
	fmt.Fprintln(stderr, told)
	if _, err := io.WriteString(stdout, out); err != nil {
		fmt.Fprintf(stderr, "blindfold: can't print the list: %v\nnext: run it again, and read all it prints\n", err)
		return 1
	}
	return 0
}

// answer gives what goes to standard output, and what it did for standard error.
func answer(args []string, stdin io.Reader, stderr io.Writer) (out, told string, problem *envfile.Problem) {
	asked, problem := parse(args)
	if problem != nil {
		return "", "", problem
	}
	for _, path := range []*string{&asked.path, &asked.from} {
		if *path == "" {
			continue
		}
		whole, err := absolute(*path)
		if err != nil {
			return "", "", &envfile.Problem{Reason: fmt.Sprintf("can't tell where %s is: %v", *path, err), Next: "give the whole path"}
		}
		*path = whole
	}
	switch asked.verb {
	case "set":
		told, problem = set(asked, stdin, stderr)
	case "remove":
		told, problem = remove(asked)
	case "copy":
		told, problem = duplicate(asked)
	default:
		out, problem = list(asked.path)
		told = "Read " + asked.path
	}
	return out, told, problem
}
