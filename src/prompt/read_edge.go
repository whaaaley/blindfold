package prompt

import (
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/term"
)

// Read takes a value from in: all of it from a pipe or a file, and one hidden line from a terminal.
// It says whether it asked, since what a pipe gives has a line break at its end that isn't part of the value.
func Read(in io.Reader, out io.Writer, question string) (value []byte, asked bool, err error) {
	file, ok := in.(*os.File)
	if !ok || !term.IsTerminal(int(file.Fd())) {
		value, err = io.ReadAll(in)
		return value, false, err
	}
	value, err = ask(file, out, question)
	return value, true, err
}

func ask(terminal *os.File, out io.Writer, question string) ([]byte, error) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(stop)
	before, err := term.MakeRaw(int(terminal.Fd()))
	if err != nil {
		return nil, err
	}
	defer term.Restore(int(terminal.Fd()), before)
	// The terminal marks what is pasted, so a line break in it is told from Enter.
	io.WriteString(out, question+"\x1b[?2004h")
	defer io.WriteString(out, "\x1b[?2004l\r\n")

	chunks := make(chan []byte)
	go pass(terminal, chunks)
	return collect(func(wait time.Duration) ([]byte, error) {
		var late <-chan time.Time
		if wait > 0 {
			late = time.After(wait)
		}
		select {
		case chunk := <-chunks:
			return chunk, nil
		case <-late:
			return nil, nil
		case <-stop:
			return nil, ErrStopped
		}
	})
}

// pass hands on what the terminal sends, until it closes. The program ends soon after the line, and this with it.
func pass(terminal io.Reader, chunks chan<- []byte) {
	defer close(chunks)
	for {
		chunk := make([]byte, 4096)
		size, err := terminal.Read(chunk)
		if err != nil {
			return
		}
		chunks <- chunk[:size]
	}
}
