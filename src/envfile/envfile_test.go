package envfile

import (
	"reflect"
	"strings"
	"testing"
)

const secret = "tok_NotARealToken000"

func refused(t *testing.T, problem *Problem, reason string) {
	t.Helper()
	if problem == nil {
		t.Fatalf("not refused, want %q", reason)
	}
	if !strings.Contains(problem.Reason, reason) || problem.Next == "" {
		t.Errorf("got %+v, want %q", *problem, reason)
	}
	if strings.Contains(problem.Reason+problem.Next, secret) {
		t.Error("the refusal shows a value")
	}
}

func TestParse(t *testing.T) {
	plain := func(key string, set bool, start, end int, comment string) Entry {
		return Entry{key, true, set, start, end, comment}
	}
	for text, want := range map[string][]Entry{
		"":                                  nil,
		"TOKEN=\nexport A=\n":               {plain("TOKEN", false, 0, 1, ""), {"export A", false, false, 1, 2, ""}},
		"A=# fill in later\n":               {plain("A", false, 0, 1, "# fill in later")},
		"A=1 # keep me\n":                   {plain("A", true, 0, 1, " # keep me")},
		"A=\"x\"  # c\n":                    {plain("A", true, 0, 1, "  # c")},
		"A=\"x\" junk\n":                    {plain("A", true, 0, 1, "")},
		"A=1\r\nB=\r\n":                     {plain("A", true, 0, 1, ""), plain("B", false, 1, 2, "")},
		"#OLD_TOKEN=abc\n\nNOEQUALS\nA=1\n": {plain("A", true, 3, 4, "")},
		"=B=1\nC=2\n":                       {{"B", false, true, 0, 1, ""}, plain("C", true, 1, 2, "")},
		"# c\x00\nB=2\n":                    {plain("B", true, 1, 2, "")},
		"\nA=1\n":                           {plain("A", true, 1, 2, "")},
		"A=1\nB":                            {plain("A", true, 0, 1, "")},
		"A=\"x\nLEAK=1\"\n\n  # y=1\n":      {plain("A", true, 0, 2, ""), {"# y", false, true, 3, 4, ""}},
		"A= \nB=1\n":                        {plain("A", true, 0, 2, "")},
		"export A=1\n":                      {{"A", false, true, 0, 1, ""}},
		"A=\nB=${A}\n":                      {plain("A", false, 0, 1, ""), plain("B", false, 1, 2, "")},
		"A=$HOME\n":                         {plain("A", true, 0, 1, "")},
	} {
		got, problem := Parse(".env", text)
		if problem != nil || len(got)+len(want) > 0 && !reflect.DeepEqual(got, want) {
			t.Errorf("%q\n got %+v %v\nwant %+v", text, got, problem, want)
		}
	}
}

func TestParseRefusesWhatStopsTheWholeFile(t *testing.T) {
	for text, reason := range map[string]string{
		"A=1\nB=\"" + secret + "\nC=z\n": "line 2 of .env opens a quote that never closes",
		"A=1\nB=x\x00y\n":                "line 2 of .env holds a NUL",
		"A\x00=1\n":                      "line 1 of .env holds a NUL",
		"A=1\n=\nB=2\n":                  "line 2 of .env is an equals sign without a key and a value",
	} {
		_, problem := Parse(".env", text)
		refused(t, problem, reason)
	}
}

func TestDecode(t *testing.T) {
	for raw, want := range map[string]string{
		"plain": "plain", "has space": "has space", "  x # c": "x", "x#c": "x", "a=b": "a=b",
		"": "", `""`: "", "  ''  ": "",
		`"a\nb"`: "a\nb", `"a\\b"`: `a\\b`, `"a\"b"`: `a\"b`, `"a\tb"`: `a\tb`, `"a\"`: `a\`,
		`"a\$B"`: "a$B", `"a\\$B"`: `a\$B`,
		`"$HOME"`: "\x00HOME\x00", "pre-${HOME}-post": "pre-\x00HOME\x00-post", `"${HOME"`: "\x00HOME\x00",
		`"a$ b"`: "a b", "a$": "a", `"${}x"`: "x", `"${A=B}x"`: "x",
		`'a\nb $B'`: `a\nb $B`, "`a\"b'c`": `a"b'c`,
		`"x" # c`: "x", `"a" # "c"`: "a",
		`"a"b"`: `a"b`, `"a"b" # c`: `a"b`, `'it''s'`: `it''s`, `"a"b"c"`: `a"b"c`,
		"\"x\nB=1": `"x`, "\"x \n": `"x`, `"a"x"#y"#z`: `a"x"#y`,
		`a\$b ${C}} $D_1-x $`: "a$b \x00C\x00} \x00D_1\x00-x ", "${D $E": "\x00D $E\x00",
		"\u00a0a\u00a0": "\u00a0a\u00a0",
	} {
		if got := decode(raw); got != want {
			t.Errorf("%q\n got %q\nwant %q", raw, got, want)
		}
	}
}

func TestChanged(t *testing.T) {
	for _, c := range []struct {
		before, after string
		change        Change
		want          string
	}{
		{"A=1\n", "A=1\nB=x\n", Change{"B", "x", false}, ""},
		{"A=one\nB=${A}\n", "B=${A}\n", Change{"A", "", true}, "B"},
		{"A=one\nB=$A\n", "A=two\nB=$A\n", Change{"A", "two", false}, "B"},
		{"A=one\nB=\"pre-${A}\"\n", "A=two\nB=\"pre-${A}\"\n", Change{"A", "two", false}, "B"},
		{"A=x\nB=${A}y\nC=$B\n", "A=z\nB=${A}y\nC=$B\n", Change{"A", "z", false}, "B, C"},
		{"B=\"x\"\n  # y=1\nC=2\n", "  # y=1\nC=2\n", Change{"B", "", true}, "the entry on line 2"},
		{"A=1\n", "A=1\n", Change{"B", "", true}, ""},
		{"A=1\n", "A=1\n", Change{"b", "x", false}, "an entry"},
		{"A=\"x\nB=1\n", "A=\"x\nB=2\n", Change{"B", "2", false}, ""},
		{"A=1\n", "A=1\nB=y\n", Change{"B", "x", false}, "B"},
	} {
		if got := strings.Join(changed(c.before, c.after, c.change), ", "); got != c.want {
			t.Errorf("%q to %q\n got %q\nwant %q", c.before, c.after, got, c.want)
		}
	}
}

func TestReport(t *testing.T) {
	entries, _ := Parse("", "B=1\nA=\nC=2\nexport F=1\n")
	template, _ := Parse("", "A=\nB=\nD=\nE=\nF=\n")
	if got, want := Report("/project/.env", entries, template), "B=***\nA=\nC=***\n\nmissing from .env: D, E, F\n\ncarrying no value: A\n"; got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
	entries, _ = Parse("", "A=1\n")
	if got := Report(".env", entries, nil); got != "A=***\n" {
		t.Errorf("got %q", got)
	}
	if got := Report(".env", nil, template); got != "\n\nmissing from .env: A, B, D, E, F\n" {
		t.Errorf("got %q", got)
	}
}

func TestEncode(t *testing.T) {
	for value, want := range map[string]string{
		"": "", "x\t": "'x\t'", "a\nb": `"a\nb"`, "it's": `"it's"`, "it's $5": `"it's \$5"`, `it's a\b`: `"it's a\b"`,
		"postgres://user@host:5432/db_1.x": "postgres://user@host:5432/db_1.x", "a=b,c+d~e^f%g-h": "a=b,c+d~e^f%g-h",
		"a b": "'a b'", "a#b": "'a#b'", `a"b`: `'a"b'`, "a`b": "'a`b'", "a$b": "'a$b'", `a\b`: `'a\b'`,
	} {
		if got, problem := encode(value); problem != nil || got != want {
			t.Errorf("%q\n got %q %v\nwant %q", value, got, problem, want)
		}
	}
	for value, reason := range map[string]string{
		secret + "\r": "carriage return", secret + "\x00": "NUL", secret + `'\new`: "read back",
	} {
		_, problem := encode(value)
		refused(t, problem, reason)
	}
}

func TestValidKey(t *testing.T) {
	for key, want := range map[string]bool{
		"STRIPE_KEY_2": true, "A": true, "stripe_key": false, "Ab": false, "1A": false, "_A": false, "A-B": false, "A B": false, "": false, "A\n": false, "A\nB": false,
	} {
		if ValidKey(key) != want {
			t.Errorf("%q: want %v", key, want)
		}
	}
}

func TestExists(t *testing.T) {
	if there, problem := Exists(".env", "A=1\n", "B", false); there || problem != nil {
		t.Error(there, problem)
	}
	if there, problem := Exists(".env", "A=1\n", "A", true); !there || problem != nil {
		t.Error(there, problem)
	}
	for text, reason := range map[string]string{
		"A=1\n":                "A is already in .env",
		"A=1\nB=2\nA=3\nA=4\n": "A stands in .env more than once, on lines 1, 3 and 4",
		"B=1\nexport A=2\n":    "A stands on line 2 of .env in a form that blindfold doesn't change",
		"A = 2\n":              "A stands on line 1 of .env in a form that blindfold doesn't change",
		"\ufeffA=1\n":          ".env begins with a byte order mark",
		"B=\"" + secret + "\n": "line 1 of .env opens a quote that never closes",
	} {
		_, problem := Exists(".env", text, "A", false)
		refused(t, problem, reason)
	}
}

func TestValue(t *testing.T) {
	if got, problem := Value(".env", "A=1\nB=${A}2\n", "B"); got != "12" || problem != nil {
		t.Error(got, problem)
	}
	for text, reason := range map[string]string{
		"B=1\n": "A is not in .env", "A=\n": "A has no value in .env",
		"A=$HOME/" + secret + "\n": "A in .env names a variable that the file doesn't define",
	} {
		_, problem := Value(".env", text, "A")
		refused(t, problem, reason)
	}
}

func TestSet(t *testing.T) {
	for _, c := range []struct{ text, key, value, want string }{
		{"# keys\nA=1\n\n", "B", "two words", "# keys\nA=1\n\nB='two words'\n"},
		{"", "A", "x", "A=x\n"},
		{"A=1", "B", "x", "A=1\nB=x"},
		{"A=1\r\n", "B", "x", "A=1\r\nB=x\r\n"},
		{"A=1\r\nC=3", "B", "x", "A=1\r\nC=3\r\nB=x"},
		{"Z=0\nA=\"x\nY\" # note\nB=2\n", "A", "z", "Z=0\nA=z # note\nB=2\n"},
		{"A=1\r\n  B=2\r\nC=3\r\n", "B", "x", "A=1\r\n  B=x\r\nC=3\r\n"},
		{"A=1\n", "A", "", "A=\n"},
	} {
		if got, problem := Set(".env", c.text, c.key, c.value); problem != nil || got != c.want {
			t.Errorf("%q\n got %q %v\nwant %q", c.text, got, problem, c.want)
		}
	}
	_, problem := Set(".env", "A= \n", "B", secret)
	refused(t, problem, "it would also change A, B in .env")
	_, problem = Set(".env", "A=1\nB=$A\n", "A", secret)
	refused(t, problem, "it would also change B in .env")
}

func TestRemove(t *testing.T) {
	for _, c := range []struct{ text, key, want string }{
		{"A=1\r\nB=2\r\nC=3\r", "B", "A=1\r\nC=3\r"},
		{"A=1\nB=2", "B", "A=1"},
		{"A=1\r\nB=2", "B", "A=1"},
		{"A=1\n", "A", ""},
		{"A=\"x\ny\"\nB=2\n", "A", "B=2\n"},
	} {
		if got, problem := Remove(".env", c.text, c.key); problem != nil || got != c.want {
			t.Errorf("%q\n got %q %v\nwant %q", c.text, got, problem, c.want)
		}
	}
	_, problem := Remove(".env", "A=1\n", "B")
	refused(t, problem, "B is not in .env")
}
