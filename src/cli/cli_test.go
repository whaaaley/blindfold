package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const secret = "tok_NotARealToken000"

type result struct {
	code        int
	out, errors string
}

// blindfold runs one command in a folder of its own, and fails when the made-up secret shows anywhere.
func blindfold(t *testing.T, input string, args ...string) result {
	t.Helper()
	var out, errors bytes.Buffer
	code := Run(args, strings.NewReader(input), &out, &errors)
	if strings.Contains(out.String()+errors.String(), secret) {
		t.Errorf("%q shows the secret:\n%s%s", args, out.String(), errors.String())
	}
	return result{code, out.String(), errors.String()}
}

func put(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0o640); err != nil {
		t.Fatal(err)
	}
	return path
}

func holds(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s\n got %q\nwant %q", path, got, want)
	}
}

func refused(t *testing.T, got result, reason string) {
	t.Helper()
	if got.code != 1 || got.out != "" || !strings.HasPrefix(got.errors, "blindfold: ") || !strings.Contains(got.errors, reason) || !strings.Contains(got.errors, "\nnext: ") {
		t.Errorf("got %+v, want a refusal with %q", got, reason)
	}
}

func TestReadListsKeysAndNoValue(t *testing.T) {
	path := put(t, ".env", "A="+secret+"\nB=\n")
	if err := os.WriteFile(path+".template", []byte("A=\nC=\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"read", path}, {path}, {"--", path}} {
		got := blindfold(t, "", args...)
		if got.code != 0 || got.out != "A=***\nB=\n\nmissing from .env: C\n\ncarrying no value: B\n" || got.errors != "Read "+path+"\n" {
			t.Errorf("%q: %+v", args, got)
		}
	}
}

func TestSetTakesTheValueFromItsInput(t *testing.T) {
	path := put(t, ".env", "A=1\n")
	if got := blindfold(t, secret+"\n", "set", path, "B"); got.code != 0 || got.out != "" || got.errors != "set B in "+path+"\n" {
		t.Errorf("%+v", got)
	}
	holds(t, path, "A=1\nB="+secret+"\n")
	refused(t, blindfold(t, secret, "set", path, "A"), "A is already in "+path)
	if got := blindfold(t, "two\n\n", "set", "--overwrite", path, "A"); got.errors != "overwrote A in "+path+"\n" {
		t.Errorf("%+v", got)
	}
	holds(t, path, "A=\"two\\n\"\nB="+secret+"\n")
}

func TestSetWritesNoValueOnlyWithEmpty(t *testing.T) {
	path := put(t, ".env", "A=1\n")
	refused(t, blindfold(t, "\n", "set", path, "B"), "no value arrived")
	refused(t, blindfold(t, secret, "set", path, "B", "--empty"), "a value arrived")
	holds(t, path, "A=1\n")
	if got := blindfold(t, "", "set", path, "B", "--empty"); got.code != 0 {
		t.Errorf("%+v", got)
	}
	holds(t, path, "A=1\nB=\n")
}

func TestSetMakesAFileThatOnlyItsOwnerReads(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if got := blindfold(t, "x", "set", path, "A"); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	holds(t, path, "A=x\n")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", info.Mode())
	}
}

func TestAnEditKeepsTheModeAndTheLink(t *testing.T) {
	path := put(t, "real.env", "A=1\n")
	link := filepath.Join(filepath.Dir(path), ".env")
	if err := os.Symlink("real.env", link); err != nil {
		t.Skipf("this system makes no link: %v", err)
	}
	if got := blindfold(t, "2", "set", "--overwrite", link, "A"); got.code != 0 {
		t.Fatalf("%+v", got)
	}
	holds(t, path, "A=2\n")
	if target, err := os.Readlink(link); err != nil || target != "real.env" {
		t.Errorf("the link is now %q, %v", target, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o640 {
		t.Errorf("mode %v", info.Mode())
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*.tmp")); len(left) > 0 {
		t.Errorf("left behind: %q", left)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	refused(t, blindfold(t, "3", "set", link, "A"), "is a link to real.env, which isn't there")
}

func TestRemove(t *testing.T) {
	path := put(t, ".env", "A=\""+secret+"\nmore\"\nB=2\n")
	if got := blindfold(t, "", "remove", path, "A"); got.code != 0 || got.out != "" || got.errors != "removed A from "+path+"\n" {
		t.Errorf("%+v", got)
	}
	holds(t, path, "B=2\n")
	refused(t, blindfold(t, "", "remove", path, "A"), "A is not in "+path)
}

func TestCopy(t *testing.T) {
	from, to := put(t, "from.env", "A="+secret+"\nE=\nF=$HOME\n"), put(t, "to.env", "B=1\n")
	if got := blindfold(t, "", "copy", from, to, "A"); got.code != 0 || got.out != "" || got.errors != "copied A from "+from+" to "+to+"\n" {
		t.Errorf("%+v", got)
	}
	holds(t, to, "B=1\nA="+secret+"\n")
	refused(t, blindfold(t, "", "copy", from, to, "A"), "A is already in "+to)
	if got := blindfold(t, "", "copy", from, to, "A", "--overwrite"); got.errors != "copied A from "+from+" over the one in "+to+"\n" {
		t.Errorf("%+v", got)
	}
	refused(t, blindfold(t, "", "copy", from, to, "C"), "C is not in "+from)
	refused(t, blindfold(t, "", "copy", from, to, "E"), "E has no value in "+from)
	refused(t, blindfold(t, "", "copy", from, to, "F"), "names a variable")
}

func TestAMissingFileNamesItsTemplate(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	refused(t, blindfold(t, "", "read", path), "there is no "+path)
	if err := os.WriteFile(path+".template", []byte("A=\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := blindfold(t, "", "remove", path, "A")
	refused(t, got, "there is no "+path)
	if !strings.Contains(got.errors, "copy "+path+".template") {
		t.Errorf("%+v", got)
	}
}

func TestAFileThatCannotBeReadIsRefused(t *testing.T) {
	refused(t, blindfold(t, "", "read", t.TempDir()), "can't read")
	path := put(t, ".env", "A="+secret+"\xff\n")
	refused(t, blindfold(t, "", "read", path), "isn't UTF-8")
	refused(t, blindfold(t, "x", "set", path, "B"), "isn't UTF-8")
	refused(t, blindfold(t, secret+"\xff", "set", put(t, ".env", ""), "B"), "the value isn't UTF-8")
	refused(t, blindfold(t, "", "read", put(t, ".env", "A=\""+secret+"\n")), "never closes")
	refused(t, blindfold(t, "x", "set", filepath.Join(t.TempDir(), "none", ".env"), "A"), "can't write")
}

func TestArguments(t *testing.T) {
	for _, c := range []struct {
		args   []string
		reason string
	}{
		{nil, "no path is given"},
		{[]string{"read", ""}, "no path is given"},
		{[]string{"read"}, "read needs a path"},
		{[]string{"set"}, "set needs a path"},
		{[]string{"remove"}, "remove needs a path"},
		{[]string{"add", ".env", "A"}, "the first word is no command"},
		{[]string{"--values", ".env"}, "--values is no flag"},
		{[]string{"read", ".env", "--overwrite"}, "--overwrite goes with set and copy alone"},
		{[]string{".env", "--overwrite"}, "--overwrite goes with set and copy alone"},
		{[]string{"remove", ".env", "A", "--overwrite"}, "--overwrite goes with set and copy alone"},
		{[]string{"read", ".env", "--empty"}, "--empty goes with set alone"},
		{[]string{"copy", "--empty", "a", "b", "A"}, "--empty goes with set alone"},
		{[]string{"read", ".env", "b.env"}, "read takes one path"},
		{[]string{"set", ".env"}, "set needs a key"},
		{[]string{"remove", ".env"}, "remove needs a key"},
		{[]string{"set", ".env", "lower"}, "a key is an uppercase letter"},
		{[]string{"remove", ".env", "A=" + secret}, "a key is an uppercase letter"},
		{[]string{"set", ".env", "A", secret}, "set takes no value as an argument"},
		{[]string{"remove", ".env", "A", "B"}, "remove takes a path and a key"},
		{[]string{"copy", "a.env"}, "copy needs two paths and a key"},
		{[]string{"copy", "a.env", "b.env"}, "copy needs two paths and a key"},
		{[]string{"copy", "a.env", "b.env", "A", "B"}, "copy needs two paths and a key"},
	} {
		refused(t, blindfold(t, "", c.args...), c.reason)
	}
}

func TestHelpAndVersion(t *testing.T) {
	for _, flag := range []string{"help", "--help", "-h"} {
		if got := blindfold(t, "", flag); got.code != 0 || got.out != page || got.errors != "" {
			t.Errorf("%s: %+v", flag, got)
		}
	}
	for _, flag := range []string{"--version", "-v"} {
		if got := blindfold(t, "", flag); got.code != 0 || !strings.HasPrefix(got.out, "blindfold ") {
			t.Errorf("%s: %+v", flag, got)
		}
	}
}
