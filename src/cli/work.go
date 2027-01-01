package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"unicode/utf8"

	"github.com/whaaaley/blindfold/src/envfile"
	"github.com/whaaaley/blindfold/src/prompt"
)

const untouched = "run it again. The file is as it was"

// text reads a file, which has to be there.
func text(path string) (string, *envfile.Problem) {
	data, err := read(path)
	if errors.Is(err, fs.ErrNotExist) {
		if _, err := read(path + ".template"); err == nil {
			return "", &envfile.Problem{Reason: "there is no " + path, Next: "copy " + path + ".template to start one"}
		}
		return "", &envfile.Problem{Reason: "there is no " + path, Next: "look at the path. blindfold set makes a new file"}
	}
	if err != nil {
		return "", &envfile.Problem{Reason: fmt.Sprintf("can't read %s: %v", path, err), Next: "give the path of a file that you may read"}
	}
	if !utf8.Valid(data) {
		return "", &envfile.Problem{Reason: path + " isn't UTF-8", Next: "have a person save it as UTF-8 in an editor"}
	}
	return string(data), nil
}

// current reads the file that an edit writes, where none yet is an empty one.
func current(path string) (string, *envfile.Problem) {
	if _, err := read(path); !errors.Is(err, fs.ErrNotExist) {
		return text(path)
	}
	if target, err := link(path); err == nil {
		return "", &envfile.Problem{Reason: path + " is a link to " + target + ", which isn't there", Next: "make that file, or point the link at another"}
	}
	return "", nil
}

func save(path, next string) *envfile.Problem {
	if err := write(path, next); err != nil {
		return &envfile.Problem{Reason: fmt.Sprintf("can't write %s: %v", path, err), Next: "see that its folder is there and that you may write to it. The file is as it was"}
	}
	return nil
}

func list(path string) (report string, problem *envfile.Problem) {
	held, problem := text(path)
	if problem != nil {
		return "", problem
	}
	entries, problem := envfile.Parse(path, held)
	if problem != nil {
		return "", problem
	}
	var wanted []envfile.Entry
	if _, err := read(path + ".template"); !errors.Is(err, fs.ErrNotExist) {
		held, problem := text(path + ".template")
		if problem != nil {
			return "", problem
		}
		if wanted, problem = envfile.Parse(path+".template", held); problem != nil {
			return "", problem
		}
	}
	return envfile.Report(path, entries, wanted), nil
}

func set(asked command, stdin io.Reader, stderr io.Writer) (string, *envfile.Problem) {
	held, problem := current(asked.path)
	if problem != nil {
		return "", problem
	}
	// Every refusal comes before the question, so nobody types a value for nothing.
	there, problem := envfile.Exists(asked.path, held, asked.key, asked.overwrite)
	if problem != nil {
		return "", problem
	}
	value, problem := take(asked, stdin, stderr)
	if problem != nil {
		return "", problem
	}
	if now, problem := current(asked.path); problem != nil {
		return "", problem
	} else if now != held {
		return "", &envfile.Problem{Reason: asked.path + " changed while the value was read", Next: "run it again"}
	}
	next, problem := envfile.Set(asked.path, held, asked.key, value)
	if problem != nil {
		return "", problem
	}
	did := "set "
	if there {
		did = "overwrote "
	}
	return did + asked.key + " in " + asked.path, save(asked.path, next)
}

func take(asked command, stdin io.Reader, stderr io.Writer) (string, *envfile.Problem) {
	data, typed, err := prompt.Read(stdin, stderr, "Value for "+asked.key+", hidden: ")
	if errors.Is(err, prompt.ErrPasted) {
		return "", &envfile.Problem{Reason: err.Error(), Next: "pipe a value of several lines in from a file. The .env is as it was"}
	}
	if err != nil {
		return "", &envfile.Problem{Reason: "got no value: " + err.Error(), Next: untouched}
	}
	if !typed {
		if short, ok := bytes.CutSuffix(data, []byte("\n")); ok {
			data = bytes.TrimSuffix(short, []byte("\r"))
		}
	}
	switch {
	case !utf8.Valid(data):
		return "", &envfile.Problem{Reason: "the value isn't UTF-8", Next: "pass it as UTF-8 text"}
	case len(data) == 0 && !asked.empty:
		return "", &envfile.Problem{Reason: "no value arrived", Next: "see that the program before the pipe prints one, or add --empty to write the key without a value"}
	case len(data) > 0 && asked.empty:
		return "", &envfile.Problem{Reason: "a value arrived, and --empty writes none", Next: "leave --empty out to write it, or pipe nothing in"}
	}
	return string(data), nil
}

func remove(asked command) (string, *envfile.Problem) {
	held, problem := text(asked.path)
	if problem != nil {
		return "", problem
	}
	next, problem := envfile.Remove(asked.path, held, asked.key)
	if problem != nil {
		return "", problem
	}
	return "removed " + asked.key + " from " + asked.path, save(asked.path, next)
}

func duplicate(asked command) (string, *envfile.Problem) {
	held, problem := current(asked.path)
	if problem != nil {
		return "", problem
	}
	there, problem := envfile.Exists(asked.path, held, asked.key, asked.overwrite)
	if problem != nil {
		return "", problem
	}
	source, problem := text(asked.from)
	if problem != nil {
		return "", problem
	}
	value, problem := envfile.Value(asked.from, source, asked.key)
	if problem != nil {
		return "", problem
	}
	next, problem := envfile.Set(asked.path, held, asked.key, value)
	if problem != nil {
		return "", problem
	}
	into := " to "
	if there {
		into = " over the one in "
	}
	return "copied " + asked.key + " from " + asked.from + into + asked.path, save(asked.path, next)
}
