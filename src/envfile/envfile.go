// Package envfile reads a .env file as Deno and Node.js do, and changes one key of it.
package envfile

// Entry is one key as it stands in the file, on the lines from Start up to End, which it doesn't hold itself.
type Entry struct {
	Key        string
	Plain      bool
	Set        bool
	Start, End int
	Comment    string
}
