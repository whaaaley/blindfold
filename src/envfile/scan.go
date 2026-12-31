package envfile

import (
	"regexp"
	"strings"
)

// blank is what Deno trims from a key, a value and the end of a file. A carriage return isn't in it, since Deno drops each one.
const blank = " \t\n"

var (
	assignment = regexp.MustCompile(`^([A-Z][A-Z0-9_]*)=[^\n]*$`)
	reference  = regexp.MustCompile(`\\\$|\$\{[^}]*\}?|\$[A-Za-z0-9_]*`)
)

// scanned is an entry with the value it is read as, which never leaves this package but through Value.
type scanned struct {
	Entry
	value  string
	open   bool // its quote never closes
	hasNul bool
}

// fill puts in the value of each $NAME and ${NAME}, and turns a backslash and a dollar into a dollar.
// A name that no key above has may come from the environment, so it stays, between NULs, which no value can hold.
func fill(value string, known map[string]string) string {
	return reference.ReplaceAllStringFunc(value, func(found string) string {
		if found == `\$` {
			return "$"
		}
		name := strings.TrimPrefix(found, "$")
		name = strings.TrimSuffix(strings.TrimPrefix(name, "{"), "}")
		if value, ok := known[name]; ok {
			return value
		}
		if name == "" || strings.Contains(name, "=") {
			return ""
		}
		return "\x00" + name + "\x00"
	})
}

// scan reads the assignments as the parser behind Deno's --env-file does, whose corners it follows on purpose.
func scan(contents string) []scanned {
	text := strings.TrimRight(strings.ReplaceAll(contents, "\r", ""), blank)
	known := map[string]string{}
	var entries []scanned

	skip := func(from int) int { return len(text) - len(strings.TrimLeft(text[from:], blank)) }
	lineEnd := func(from int) int {
		if at := strings.IndexByte(text[from:], '\n'); at >= 0 {
			return from + at
		}
		return len(text)
	}
	// add takes the entry whose key begins at from and whose value ends at to.
	add := func(key, value, comment string, fills, open bool, from, to int) {
		read := value
		if fills {
			read = fill(value, known)
		}
		known[key] = read
		first := strings.Trim(text[strings.LastIndexByte(text[:from], '\n')+1:lineEnd(from)], blank)
		match := assignment.FindStringSubmatch(first)
		entries = append(entries, scanned{
			Entry: Entry{
				Key: key, Plain: match != nil && match[1] == key, Set: read != "", Comment: comment,
				Start: strings.Count(text[:from], "\n"), End: strings.Count(text[:to], "\n") + 1,
			},
			value: read, open: open, hasNul: strings.Contains(key+value, "\x00"),
		})
	}

	for pos := skip(0); pos < len(text); {
		// The line after a blank one or a comment isn't trimmed, so an indented # there reads as a key.
		if text[pos] == '\n' || text[pos] == '#' {
			pos = lineEnd(pos) + 1
			continue
		}
		start := pos
		width := strings.IndexAny(text[start:], "=\n")
		if width < 0 {
			break
		}
		equals := start + width
		if text[equals] == '\n' {
			pos = skip(equals)
			continue
		}
		name := strings.Trim(text[start:equals], blank)
		if equals+1 == len(text) || text[equals+1] == '\n' {
			add(name, "", "", false, false, start, equals)
			pos = equals + 1
			continue
		}

		// This runs over line breaks, so a value of only spaces goes on into the next line.
		pos = skip(equals + 1)
		if name == "" {
			continue
		}
		key := name
		if rest, ok := strings.CutPrefix(name, "export "); ok {
			key = strings.Trim(rest, blank)
		}

		if quote := text[pos]; strings.IndexByte("\"'`", quote) >= 0 {
			inner := strings.IndexByte(text[pos+1:], quote)
			if inner < 0 {
				end := lineEnd(pos)
				add(key, text[pos:end], "", false, true, start, pos)
				pos = skip(end)
				continue
			}
			end := lineEnd(pos + 1 + inner)
			closing := closes(text, quote, pos+1+inner, end)
			value, tail := text[pos+1:closing], text[closing+1:end]
			if quote == '"' {
				value = strings.ReplaceAll(value, `\n`, "\n")
			}
			if !strings.HasPrefix(strings.Trim(tail, blank), "#") {
				tail = ""
			}
			add(key, value, tail, quote == '"', false, start, closing)
			pos = end
			continue
		}

		end := lineEnd(pos)
		value, comment := text[pos:end], ""
		if hash := strings.IndexByte(value, '#'); hash >= 0 {
			// The comment begins at the spaces before its #, which reach back to the equals at most.
			comment = text[len(strings.TrimRight(text[:pos+hash], " \t")):end]
			value = value[:hash]
		}
		add(key, strings.Trim(value, blank), comment, true, false, start, pos)
		pos = skip(end)
	}
	return entries
}

// closes finds the quote that ends a value: the first, unless more than a comment stands behind it on its line.
// Then it is the last one before a comment, or the one at the end of the line.
func closes(text string, quote byte, first, end int) int {
	if strings.HasPrefix(strings.Trim(text[first+1:end], blank), "#") {
		return first
	}
	last := first
	for at := end - 1; at > first; at-- {
		if text[at] != quote {
			continue
		}
		behind := strings.Trim(text[at+1:end], blank)
		if strings.HasPrefix(behind, "#") {
			return at
		}
		if behind == "" {
			last = at
		}
	}
	return last
}
