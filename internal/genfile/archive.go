package genfile

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

const (
	LicenseFile     = "LICENSE"
	archiveURL      = "https://codeload.github.com/%s/tar.gz/refs/tags/%s"
	archiveName     = "%s-%s.tar.gz"
	fetchTimeout    = 5 * time.Minute
	maxArchiveBytes = 64 << 20
	dirMode         = 0o750
	errFetch        = "fetching %s: %w"
	errStatus       = "fetching %s: %s"
	errChecksum     = "%s %s has SHA-256 %s, want %s"
	errArchive      = "reading the %s %s archive: %w"
	errCacheRead    = "reading the cached %s: %w"
	errCreate       = "creating %s: %w"
	errRemove       = "removing the stale %s: %w"
	reportFile      = "%s %d bytes\n"
	errTooLarge     = "%s is larger than %d bytes"
	errMissing      = "%s %s has no %s"
	errCompress     = "compressing %s: %w"
	cacheFlag       = "cache"
	cacheUsage      = "directory holding the upstream archives; they are downloaded into it when missing"
	paxCommit       = "comment"
	errNoCommit     = "the archive names no commit in its global header"
)

type Archive struct {
	Repo    string
	Version string
	SHA256  string
	License string
}

type Files map[string][]byte

type Tree struct {
	Commit string
	Files  Files
}

func MkdirAll(dir string) error {
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return fmt.Errorf(errCreate, dir, err)
	}
	return nil
}

func CacheFlag() *string { return flag.String(cacheFlag, token.TextNone, cacheUsage) }

func Compress(sources map[string]string, suffix string) (Files, error) {
	out := make(Files, len(sources))
	for name, src := range sources {
		data, err := Gzip([]byte(src))
		if err != nil {
			return nil, fmt.Errorf(errCompress, name, err)
		}
		out[name+suffix] = data
	}
	return out, nil
}

func WriteDir(dir string, files Files, log io.Writer) error {
	if err := MkdirAll(dir); err != nil {
		return err
	}
	direct, nested := Files{}, map[string]Files{}
	for name, data := range files {
		sub, rest, ok := strings.Cut(name, string(rune(token.CharSlash)))
		if !ok {
			direct[name] = data
			continue
		}
		if nested[sub] == nil {
			nested[sub] = Files{}
		}
		nested[sub][rest] = data
	}
	existing, err := os.ReadDir(dir)
	if err != nil {
		return hostfs.ListError(dir, err)
	}
	for _, e := range existing {
		_, keepFile := direct[e.Name()]
		_, keepDir := nested[e.Name()]
		if keepFile && !e.IsDir() || keepDir && e.IsDir() {
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return fmt.Errorf(errRemove, e.Name(), err)
		}
	}
	for _, sub := range slices.Sorted(maps.Keys(nested)) {
		if err := WriteDir(filepath.Join(dir, sub), nested[sub], log); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(direct)) {
		path := filepath.Join(dir, name)
		if err := Write(path, direct[name]); err != nil {
			return err
		}
		fmt.Fprintf(log, reportFile, path, len(direct[name]))
	}
	return nil
}

func (a Archive) Missing(name string) error { return fmt.Errorf(errMissing, a.Repo, a.Version, name) }

func (a Archive) url() string { return fmt.Sprintf(archiveURL, a.Repo, a.Version) }

func (a Archive) fileName() string { return fmt.Sprintf(archiveName, path.Base(a.Repo), a.Version) }

func (a Archive) Load(ctx context.Context, cacheDir string, keep func(rel string) bool) (Tree, error) {
	data, err := a.bytes(ctx, cacheDir)
	if err != nil {
		return Tree{}, err
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != a.SHA256 {
		return Tree{}, fmt.Errorf(errChecksum, a.Repo, a.Version, got, a.SHA256)
	}
	tree, err := untar(data, keep)
	if err != nil {
		return Tree{}, fmt.Errorf(errArchive, a.Repo, a.Version, err)
	}
	return tree, nil
}

func (a Archive) bytes(ctx context.Context, cacheDir string) (_ []byte, err error) {
	if cacheDir == token.TextNone {
		return a.fetch(ctx)
	}
	if err := MkdirAll(cacheDir); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(cacheDir)
	if err != nil {
		return nil, fmt.Errorf(errCacheRead, cacheDir, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	data, err := root.ReadFile(a.fileName())
	if err == nil {
		return data, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf(errCacheRead, a.fileName(), err)
	}
	if data, err = a.fetch(ctx); err != nil {
		return nil, err
	}
	return data, Write(filepath.Join(cacheDir, a.fileName()), data)
}

func (a Archive) fetch(ctx context.Context) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.url(), http.NoBody)
	if err != nil {
		return nil, fmt.Errorf(errFetch, a.url(), err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(errFetch, a.url(), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(errStatus, a.url(), resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxArchiveBytes+1))
	if err != nil {
		return nil, fmt.Errorf(errFetch, a.url(), err)
	}
	if len(data) > maxArchiveBytes {
		return nil, fmt.Errorf(errTooLarge, a.url(), maxArchiveBytes)
	}
	return data, nil
}

func untar(data []byte, keep func(string) bool) (_ Tree, err error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return Tree{}, err
	}
	defer func() { err = errors.Join(err, zr.Close()) }()
	tree := Tree{Files: Files{}}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			if tree.Commit == token.TextNone {
				return Tree{}, errors.New(errNoCommit)
			}
			return tree, nil
		}
		if err != nil {
			return Tree{}, err
		}
		if h.Typeflag == tar.TypeXGlobalHeader {
			tree.Commit = h.PAXRecords[paxCommit]
			continue
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		_, rel, ok := strings.Cut(h.Name, token.TextPathSeparator)
		if !ok || !keep(rel) {
			continue
		}
		body, err := io.ReadAll(tr)
		if err != nil {
			return Tree{}, err
		}
		tree.Files[rel] = body
	}
}
