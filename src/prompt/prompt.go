// Package prompt asks for one line at a terminal and shows nothing of it.
package prompt

import (
	"bytes"
	"errors"
	"time"
	"unicode/utf8"
)

type Status int

const (
	Typing Status = iota
	Done
	Cancelled
	Pasted
)

var (
	ErrCancelled = errors.New("cancelled at the prompt")
	ErrPasted    = errors.New("the prompt takes one line, and more was pasted")
	ErrClosed    = errors.New("the terminal closed before a value was entered")
	// ErrStopped is a signal, by when the terminal shows what is typed again.
	ErrStopped = errors.New("stopped at the prompt")
)

const (
	pasteStart = "\x1b[200~"
	pasteEnd   = "\x1b[201~"
	longest    = 16 // bytes, more than any key sends
	// What comes this soon after Enter is the rest of a paste that SSH or tmux split in two.
	quiet = 300 * time.Millisecond
	// A paste is read to its end, unless nothing comes for this long.
	stalled = 10 * time.Second
)

// State is what was typed so far. Escape holds a key sequence that has not arrived whole.
type State struct {
	Bytes   []byte
	Status  Status
	Escape  []byte
	Pasting bool
}

// Apply takes the next bytes: Enter ends the line, Ctrl-C and Ctrl-D cancel, Backspace erases, and other keys do nothing.
// More than one line is a paste, which is dropped whole.
func (s State) Apply(chunk []byte) State {
	if s.Status == Pasted {
		return s.drain(chunk)
	}
	for at, char := range chunk {
		if len(s.Escape) == 1 && char != '[' && char != 'O' {
			s.Escape = nil
		}
		if len(s.Escape) > 0 || char == 0x1b {
			s = s.escape(char)
			continue
		}
		rest := chunk[at+1:]
		switch {
		case char == '\n' || char == '\r':
			if s.Pasting {
				return State{Status: Pasted, Pasting: true}.drain(rest)
			}
			if len(rest) > 0 && !(char == '\r' && string(rest) == "\n") {
				return State{Status: Pasted}
			}
			return State{Bytes: s.Bytes, Status: Done}
		case (char == 0x03 || char == 0x04) && !s.Pasting:
			return State{Status: Cancelled}
		case (char == 0x08 || char == 0x7f) && !s.Pasting:
			_, size := utf8.DecodeLastRune(s.Bytes)
			s.Bytes = s.Bytes[:len(s.Bytes)-size]
		case char >= 0x20 && char != 0x7f || char == '\t':
			s.Bytes = append(s.Bytes, char)
		}
	}
	return s
}

func (s State) escape(char byte) State {
	s.Escape = append(s.Escape, char)
	size := len(s.Escape)
	whole := size > 2 && (s.Escape[1] == 'O' || char >= 0x40 && char <= 0x7e)
	if !whole && size <= longest {
		return s
	}
	switch string(s.Escape) {
	case pasteStart:
		s.Pasting = true
	case pasteEnd:
		s.Pasting = false
	}
	s.Escape = nil
	return s
}

// drain drops a paste up to its end, and keeps the last bytes, since that end can come in two parts.
func (s State) drain(chunk []byte) State {
	if !s.Pasting {
		return s
	}
	s.Escape = append(s.Escape, chunk...)
	if bytes.Contains(s.Escape, []byte(pasteEnd)) {
		return State{Status: Pasted}
	}
	s.Escape = s.Escape[max(0, len(s.Escape)-len(pasteEnd)+1):]
	return s
}

// collect reads a line. next waits for bytes, for ever when wait is 0, and gives none when nothing came or the terminal closed.
// After a paste or a cancel it goes on until all is quiet, or the rest would show on the screen.
func collect(next func(wait time.Duration) ([]byte, error)) ([]byte, error) {
	var state State
	for state.Status == Typing {
		chunk, err := next(0)
		if err != nil {
			return nil, err
		}
		if len(chunk) == 0 {
			return nil, ErrClosed
		}
		state = state.Apply(chunk)
	}
	for state.Pasting {
		chunk, err := next(stalled)
		if err != nil {
			return nil, err
		}
		if len(chunk) == 0 {
			break
		}
		state = state.Apply(chunk)
	}
	for {
		chunk, err := next(quiet)
		if err != nil {
			return nil, err
		}
		if len(chunk) == 0 {
			break
		}
		if state.Status == Done {
			state = State{Status: Pasted}
		}
	}
	switch state.Status {
	case Typing, Done:
	case Cancelled:
		return nil, ErrCancelled
	case Pasted:
		return nil, ErrPasted
	}
	return state.Bytes, nil
}
