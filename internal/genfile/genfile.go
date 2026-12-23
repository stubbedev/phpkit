package genfile

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	tempPattern = ".*.tmp"
	errTemp     = "creating a temporary file for %s: %w"
	errWrite    = "writing %s: %w"
	errRename   = "renaming %s to %s: %w"
	errCommand  = "running %s %v: %w: %s"
)

func Write(name string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), filepath.Base(name)+tempPattern)
	if err != nil {
		return fmt.Errorf(errTemp, name, err)
	}
	_, err = tmp.Write(data)
	if err := errors.Join(err, tmp.Close()); err != nil {
		return errors.Join(fmt.Errorf(errWrite, tmp.Name(), err), os.Remove(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), name); err != nil {
		return errors.Join(fmt.Errorf(errRename, tmp.Name(), name, err), os.Remove(tmp.Name()))
	}
	return nil
}

func Gzip(data []byte) ([]byte, error) {
	var out bytes.Buffer
	w, err := gzip.NewWriterLevel(&out, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func Output(stdin []byte, name string, args ...string) ([]byte, error) {
	var stderr bytes.Buffer
	cmd := exec.Command(name, args...) //nolint:gosec // the generators run docker with their own arguments
	cmd.Stdin = bytes.NewReader(stdin)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf(errCommand, name, args, err, stderr.String())
	}
	return out, nil
}
