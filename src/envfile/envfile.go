// Package envfile reads a .env file as Deno and Node.js do, and changes one key of it.
package envfile

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Entry is one key as it stands in the file, on the lines from Start up to End, which it doesn't hold itself.
// It is Plain when its first line reads KEY=value, and Comment is what stands behind the value, from the spaces before its #.
type Entry struct {
	Key        string
	Plain      bool
	Set        bool
	Start, End int
	Comment    string
}

// Problem is a reason for no answer, and what to do about it. Neither ever holds a value.
type Problem struct{ Reason, Next string }

// Change is what an edit means to do to one key.
type Change struct {
	Key, Value string
	Remove     bool
}

var (
	keyForm = regexp.MustCompile(`^[A-Z][A-Z0-9_]*\z`)
	bare    = regexp.MustCompile(`^[A-Za-z0-9_./:@%+,=~^-]*\z`)
)

const byHand = "have a person mend that line in an editor, then run it again"

// ValidKey says whether blindfold lists and changes a key of this name.
func ValidKey(key string) bool { return keyForm.MatchString(key) }

// Parse lists the keys, and refuses a file that no program would read as it looks.
func Parse(name, text string) ([]Entry, *Problem) {
	read := scan(text)
	for _, fault := range []struct {
		here func(scanned) bool
		says string
	}{
		{func(entry scanned) bool { return entry.open }, "opens a quote that never closes"},
		{func(entry scanned) bool { return entry.hasNul }, "holds a NUL, for which the whole file is skipped"},
		{func(entry scanned) bool { return entry.Key == "" }, "is an equals sign without a key and a value, at which reading stops"},
	} {
		if at := slices.IndexFunc(read, fault.here); at >= 0 {
			return nil, &Problem{fmt.Sprintf("line %d of %s %s", read[at].Start+1, name, fault.says), byHand}
		}
	}
	var entries []Entry
	for _, entry := range read {
		entries = append(entries, entry.Entry)
	}
	return entries, nil
}

// Report is what read prints: the keys, those the template has beyond them, and those without a value.
func Report(name string, entries, template []Entry) string {
	var out strings.Builder
	present := map[string]bool{}
	var missing, unset []string
	for _, entry := range entries {
		if !entry.Plain {
			continue
		}
		present[entry.Key] = true
		stars := "***"
		if !entry.Set {
			stars = ""
			unset = append(unset, entry.Key)
		}
		out.WriteString(entry.Key + "=" + stars + "\n")
	}
	if len(present) == 0 {
		out.WriteString("\n")
	}
	for _, entry := range template {
		if entry.Plain && !present[entry.Key] {
			missing = append(missing, entry.Key)
		}
	}
	if missing != nil {
		fmt.Fprintf(&out, "\nmissing from %s: %s\n", filepath.Base(name), strings.Join(missing, ", "))
	}
	if unset != nil {
		fmt.Fprintf(&out, "\ncarrying no value: %s\n", strings.Join(unset, ", "))
	}
	return out.String()
}

// find gives the one entry of a key, or none, and refuses a key that stands there twice or in another form.
func find(name, text, key string) (*Entry, *Problem) {
	if strings.HasPrefix(text, "\ufeff") {
		return nil, &Problem{name + " begins with a byte order mark, which is read as part of the first key", "have a person save it as UTF-8 without that mark, then run it again"}
	}
	entries, problem := Parse(name, text)
	if problem != nil {
		return nil, problem
	}
	var held, other []Entry
	for _, entry := range entries {
		if entry.Key != key {
			continue
		}
		held = append(held, entry)
		if !entry.Plain {
			other = append(other, entry)
		}
	}
	switch {
	case other != nil:
		return nil, &Problem{fmt.Sprintf("%s stands on %s of %s in a form that blindfold doesn't change", key, lines(other), name), "have a person write it as " + key + "=<value> in an editor, without export and without spaces around the ="}
	case len(held) > 1:
		return nil, &Problem{fmt.Sprintf("%s stands in %s more than once, on %s", key, name, lines(held)), "have a person delete all but one in an editor. The first is the one that counts"}
	case held == nil:
		return nil, nil
	}
	return &held[0], nil
}

func lines(entries []Entry) string {
	var numbers []string
	for _, entry := range entries {
		numbers = append(numbers, fmt.Sprint(entry.Start+1))
	}
	last := len(numbers) - 1
	if last == 0 {
		return "line " + numbers[0]
	}
	return "lines " + strings.Join(numbers[:last], ", ") + " and " + numbers[last]
}

// Exists says whether the key is there already, and refuses that unless it may be overwritten.
func Exists(name, text, key string, overwrite bool) (bool, *Problem) {
	entry, problem := find(name, text, key)
	if problem != nil {
		return false, problem
	}
	if entry != nil && !overwrite {
		return true, &Problem{key + " is already in " + name, "pass --overwrite to replace its value"}
	}
	return entry != nil, nil
}

// Value gives the value of a key for a copy, and refuses one that only the environment can fill.
func Value(name, text, key string) (string, *Problem) {
	entry, problem := find(name, text, key)
	switch {
	case problem != nil:
		return "", problem
	case entry == nil:
		return "", absent(name, key)
	case !entry.Set:
		return "", &Problem{key + " has no value in " + name, "set it there first, then copy it"}
	}
	read := scan(text)
	value := read[slices.IndexFunc(read, func(entry scanned) bool { return entry.Key == key })].value
	if strings.Contains(value, "\x00") {
		return "", &Problem{key + " in " + name + " names a variable that the file doesn't define, so its value isn't known", "set it with blindfold set, from what fills that variable"}
	}
	return value, nil
}

func absent(name, key string) *Problem {
	return &Problem{key + " is not in " + name, "run blindfold read " + name + " for the keys it holds"}
}

// Set gives the text with the key set to the value: in place of the old lines, or at the end.
func Set(name, text, key, value string) (string, *Problem) {
	written, problem := encode(value)
	if problem != nil {
		return "", problem
	}
	entry, problem := find(name, text, key)
	if problem != nil {
		return "", problem
	}
	line := key + "=" + written
	next := ""
	switch {
	case entry != nil:
		all := strings.Split(text, "\n")
		old := strings.Join(all[entry.Start:entry.End], "\n")
		indent := old[:len(old)-len(strings.TrimLeft(old, " \t"))]
		end := ""
		if strings.HasSuffix(old, "\r") {
			end = "\r"
		}
		next = strings.Join(slices.Concat(all[:entry.Start], []string{indent + line + entry.Comment + end}, all[entry.End:]), "\n")
	case text == "":
		next = line + "\n"
	default:
		end := "\n"
		if at := strings.IndexByte(text, '\n'); at > 0 && text[at-1] == '\r' {
			end = "\r\n"
		}
		if strings.HasSuffix(text, "\n") {
			next = text + line + end
		} else {
			next = text + end + line
		}
	}
	return verify(name, text, next, Change{Key: key, Value: value})
}

// Remove gives the text without any line of the key.
func Remove(name, text, key string) (string, *Problem) {
	entry, problem := find(name, text, key)
	if problem != nil {
		return "", problem
	}
	if entry == nil {
		return "", absent(name, key)
	}
	all := strings.Split(text, "\n")
	next := strings.Join(slices.Concat(all[:entry.Start], all[entry.End:]), "\n")
	// A last line without a line break takes the one before it along.
	if entry.End == len(all) {
		next = strings.TrimSuffix(next, "\r")
	}
	return verify(name, text, next, Change{Key: key, Remove: true})
}

// verify lets an edit through only when every other key still reads as before.
func verify(name, before, after string, change Change) (string, *Problem) {
	if others := changed(before, after, change); others != nil {
		return "", &Problem{fmt.Sprintf("it would also change %s in %s, so nothing was written", strings.Join(others, ", "), name), "have a person make this change in an editor. A value that names the key as $" + change.Key + " changes with it, and one of only spaces goes on into the next line"}
	}
	return after, nil
}

// changed names each key that reads differently from what the change alone would do.
// A key that read doesn't list is named by its line, since it can be part of a value.
func changed(before, after string, change Change) []string {
	old, now := scan(before), scan(after)
	want, got := map[string][]string{}, map[string][]string{}
	var names []string
	note := func(into map[string][]string, key, value string) {
		if want[key] == nil && got[key] == nil {
			names = append(names, key)
		}
		into[key] = append(into[key], value)
	}
	there := false
	for _, entry := range old {
		if entry.Key != change.Key {
			note(want, entry.Key, entry.value)
			continue
		}
		there = true
		if !change.Remove {
			note(want, entry.Key, change.Value)
		}
	}
	if !there && !change.Remove {
		note(want, change.Key, change.Value)
	}
	for _, entry := range now {
		note(got, entry.Key, entry.value)
	}
	var differ []string
	for _, name := range names {
		if slices.Equal(want[name], got[name]) {
			continue
		}
		if ValidKey(name) {
			differ = append(differ, name)
			continue
		}
		all := slices.Concat(now, old)
		at := slices.IndexFunc(all, func(entry scanned) bool { return entry.Key == name })
		if at < 0 {
			differ = append(differ, "an entry")
			continue
		}
		differ = append(differ, fmt.Sprintf("the entry on line %d", all[at].Start+1))
	}
	return differ
}

func decode(raw string) string { return scan("A=" + raw)[0].value }

// encode writes a value so that it reads back exactly, and refuses one that no form can hold.
func encode(value string) (string, *Problem) {
	for part, named := range map[string]string{"\r": "a carriage return, which is dropped from a .env", "\x00": "a NUL, for which a .env is skipped"} {
		if strings.Contains(value, part) {
			return "", &Problem{"the value holds " + named, "take it out, and pass the value again"}
		}
	}
	if bare.MatchString(value) {
		return value, nil
	}
	forms := []string{`"` + strings.NewReplacer("$", `\$`, "\n", `\n`).Replace(value) + `"`}
	if !strings.ContainsAny(value, "'\n") {
		forms = []string{"'" + value + "'", forms[0]}
	}
	for _, form := range forms {
		if decode(form) == value {
			return form, nil
		}
	}
	return "", &Problem{"the value couldn't be read back as it is", "change it where it comes from. With a single quote or a line break in it, it can hold neither a backslash before an n nor a double quote before a #"}
}
