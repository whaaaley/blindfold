package prompt

import (
	"strings"
	"testing"
	"time"
)

func TestApply(t *testing.T) {
	pasted := State{Status: Pasted}
	for _, c := range []struct {
		chunks []string
		want   State
	}{
		{[]string{"ab\x1bc\r"}, State{Bytes: []byte("abc"), Status: Done}},
		{[]string{"a\n"}, State{Bytes: []byte("a"), Status: Done}},
		{[]string{"a\r\n"}, State{Bytes: []byte("a"), Status: Done}},
		{[]string{"a", "b"}, State{Bytes: []byte("ab")}},
		{[]string{"a\rb"}, pasted},
		{[]string{"one\rtwo\rthree\r"}, pasted},
		{[]string{"a\r\r"}, pasted},
		{[]string{"a\r\nb"}, pasted},
		{[]string{"a\n\n"}, pasted},
		{[]string{"\x1b[200~ab c\x1b[201~\r"}, State{Bytes: []byte("ab c"), Status: Done}},
		{[]string{"\x1b[200~one\n"}, State{Status: Pasted, Pasting: true}},
		{[]string{"\x1b[200~one\ntwo\x1b[2"}, State{Status: Pasted, Escape: []byte("wo\x1b[2"), Pasting: true}},
		{[]string{"\x1b[200~one\ntwo\x1b[2", "01~"}, pasted},
		{[]string{"\x1b[200~one\n", "three"}, State{Status: Pasted, Escape: []byte("three"), Pasting: true}},
		{[]string{"\x1b[20"}, State{Escape: []byte("\x1b[20")}},
		{[]string{"\x1b[20", "0~ab"}, State{Bytes: []byte("ab"), Pasting: true}},
		{[]string{"\x1b[20", "0~ab", "\x1b[201~\r"}, State{Bytes: []byte("ab"), Status: Done}},
		{[]string{"\x1b[200~a\x03\x7fb\x1b[201~\r"}, State{Bytes: []byte("ab"), Status: Done}},
		{[]string{"\x1b[Da\x1bOAbc\r"}, State{Bytes: []byte("abc"), Status: Done}},
		{[]string{"a\x1b[\x7fb\r"}, State{Bytes: []byte("a"), Status: Done}},
		{[]string{"\x1b[" + strings.Repeat("1", 15) + "a\r"}, State{Bytes: []byte("a"), Status: Done}},
		{[]string{"\x1b[200~ab\x1b", "[201~\r"}, State{Bytes: []byte("ab"), Status: Done}},
		{[]string{"ab\x03"}, State{Status: Cancelled}},
		{[]string{"ab\x04"}, State{Status: Cancelled}},
		{[]string{"aé\x08b\x7f\r"}, State{Bytes: []byte("a"), Status: Done}},
		{[]string{"\x7fa\r"}, State{Bytes: []byte("a"), Status: Done}},
		{[]string{"a\tb\x01\r"}, State{Bytes: []byte("a\tb"), Status: Done}},
	} {
		var got State
		for _, chunk := range c.chunks {
			got = got.Apply([]byte(chunk))
		}
		if string(got.Bytes) != string(c.want.Bytes) || string(got.Escape) != string(c.want.Escape) || got.Status != c.want.Status || got.Pasting != c.want.Pasting {
			t.Errorf("%q\n got %+v\nwant %+v", c.chunks, got, c.want)
		}
	}
}

func TestCollect(t *testing.T) {
	for _, c := range []struct {
		chunks []string
		want   string
		err    error
	}{
		{[]string{"a", "b\r"}, "ab", nil},
		{[]string{"\r"}, "", nil},
		{[]string{"a\r", "b\r", "c"}, "", ErrPasted},
		{[]string{"\x1b[200~a\n", "b", "\x1b[201~", "c"}, "", ErrPasted},
		{[]string{"\x1b[200~a\n"}, "", ErrPasted},
		{[]string{"a\x03", "b"}, "", ErrCancelled},
		{[]string{"a"}, "", ErrClosed},
		{[]string{"a", "stop"}, "", ErrStopped},
		{[]string{"\x1b[200~a\n", "stop"}, "", ErrStopped},
		{[]string{"a\r", "stop"}, "", ErrStopped},
	} {
		left := c.chunks
		got, err := collect(func(time.Duration) ([]byte, error) {
			if len(left) == 0 {
				return nil, nil
			}
			chunk := left[0]
			left = left[1:]
			if chunk == "stop" {
				return nil, ErrStopped
			}
			return []byte(chunk), nil
		})
		if string(got) != c.want || err != c.err || len(left) > 0 {
			t.Errorf("%q: got %q %v, with %q unread", c.chunks, got, err, left)
		}
	}
}
