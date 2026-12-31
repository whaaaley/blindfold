package cli

import (
	"io/fs"
	"os"
	"path/filepath"
)

func absolute(path string) (string, error) { return filepath.Abs(path) }

func read(path string) ([]byte, error) { return os.ReadFile(path) }

// link gives where a link points, and no error only for a link.
func link(path string) (string, error) { return os.Readlink(path) }

// write puts the text into a file beside the old one, which then takes its place. A link still points to it, and it keeps its mode.
func write(path string, text string) error {
	mode := fs.FileMode(0o600)
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode()
	}
	file, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := file.Chmod(mode); err != nil {
		return err
	}
	if _, err := file.WriteString(text); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
