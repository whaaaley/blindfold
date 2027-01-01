package cli

import (
	"slices"
	"strings"

	"github.com/whaaaley/blindfold/src/envfile"
)

type command struct {
	verb             string
	from, path, key  string
	overwrite, empty bool
}

var verbs = []string{"read", "set", "remove", "copy"}

const usage = "run blindfold read|set|remove <path> [KEY], or blindfold copy <from> <to> <KEY>"

// parse reads the words of one command. No refusal repeats a word that could be a value.
func parse(args []string) (command, *envfile.Problem) {
	var asked command
	var words []string
	for at, arg := range args {
		if arg == "--" {
			words = append(words, args[at+1:]...)
			break
		}
		switch {
		case arg == "--overwrite":
			asked.overwrite = true
		case arg == "--empty":
			asked.empty = true
		case strings.HasPrefix(arg, "-") && arg != "-":
			name, _, _ := strings.Cut(arg, "=")
			return asked, &envfile.Problem{Reason: name + " is no flag", Next: "run blindfold help for the ones there are"}
		default:
			words = append(words, arg)
		}
	}
	switch {
	case len(words) == 0 || slices.Contains(words, ""):
		return asked, &envfile.Problem{Reason: "no path is given", Next: usage}
	case slices.Contains(verbs, words[0]):
		asked.verb, words = words[0], words[1:]
	case len(words) == 1:
		asked.verb = "read"
	default:
		return asked, &envfile.Problem{Reason: "the first word is no command", Next: usage}
	}

	verb := asked.verb
	switch {
	case asked.overwrite && verb != "set" && verb != "copy":
		return asked, &envfile.Problem{Reason: "--overwrite goes with set and copy alone", Next: "leave it out"}
	case asked.empty && verb != "set":
		return asked, &envfile.Problem{Reason: "--empty goes with set alone", Next: "leave it out"}
	case verb == "copy" && len(words) != 3:
		return asked, &envfile.Problem{Reason: "copy needs two paths and a key", Next: "run blindfold copy <from> <to> <KEY>"}
	case len(words) == 0:
		return asked, &envfile.Problem{Reason: verb + " needs a path", Next: usage}
	case verb == "read" && len(words) > 1:
		return asked, &envfile.Problem{Reason: "read takes one path", Next: "put a path with spaces in it into quotes"}
	case verb == "read":
		asked.path = words[0]
		return asked, nil
	case len(words) == 1:
		return asked, &envfile.Problem{Reason: verb + " needs a key", Next: "run blindfold " + verb + " <path> <KEY>"}
	case verb == "set" && len(words) > 2:
		return asked, &envfile.Problem{Reason: "set takes no value as an argument, where others could see it", Next: "pipe it in from the program or the file that holds it, or type it at the prompt"}
	case verb == "remove" && len(words) > 2:
		return asked, &envfile.Problem{Reason: "remove takes a path and a key", Next: "run blindfold remove <path> <KEY>"}
	}
	if verb == "copy" {
		asked.from, words = words[0], words[1:]
	}
	asked.path, asked.key = words[0], words[1]
	if !envfile.ValidKey(asked.key) {
		return asked, &envfile.Problem{Reason: "a key is an uppercase letter, then uppercase letters, digits or underscores", Next: "write it as blindfold read lists it, such as STRIPE_KEY"}
	}
	return asked, nil
}
