// Package scripts tells what runs in a project without any framework: the scripts and binaries of
// composer.json, the files that Composer loads by themselves, and its plugins.
package scripts

import (
	"encoding/json/jsontext"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/token"
)

const (
	name             = "scripts"
	namespace        = `Composer\`
	classPlugin      = `Composer\Plugin\PluginInterface`
	classSubscriber  = `Composer\EventDispatcher\EventSubscriberInterface`
	subscribedEvents = "getSubscribedEvents"
	pluginMethods    = "activate deactivate uninstall"
	commandMethods   = "configure initialize interact execute __invoke"

	keyScripts     = "scripts"
	keyBin         = "bin"
	keyAutoload    = "autoload"
	keyAutoloadDev = "autoload-dev"
	keyFiles       = "files"
	keyExtra       = "extra"
	keyClass       = "class"

	quote        = '"'
	referTo      = "@"
	wordQuotes   = `"'`
	optionStart  = "-"
	pathOfPHP    = "php"
	phpExtension = ".php"
)

// Plugin applies to every project.
func Plugin() plugins.Plugin {
	return plugins.Plugin{Name: name, Discover: func(p plugins.Project) (plugins.Facts, error) {
		m := manifest{p}
		sources, err := m.sources()
		return plugins.Facts{Sources: sources, Calls: m.calls()}, err
	}}
}

func (m manifest) calls() calling.Rules {
	return calling.Rules{
		Own:         []string{namespace},
		Conventions: []calling.Convention{{Kind: calling.Script, Base: classPlugin, Methods: calling.Methods{Each: strings.Fields(pluginMethods)}}},
		Holding:     []calling.Holding{{Kind: calling.Script, Base: classSubscriber, Members: []string{subscribedEvents}, On: calling.IsSubject, Own: true}},
		Files: []calling.Files{{
			List: func() ([]string, error) { return []string{m.project.Autoload.Layout().Manifest}, nil },
			Read: m.read,
		}},
	}
}

type manifest struct{ project plugins.Project }

// sources gives the PHP that composer.json runs of which the name does not say what it is, as bin/console.
func (m manifest) sources() (paths []string, err error) {
	path := m.project.Autoload.Layout().Manifest
	src, err := hostfs.ReadString(m.project.Host.FS, path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, hostfs.ReadError(path, err)
	}
	var found calling.Found
	if err := m.read(path, src, &found); err != nil {
		return nil, err
	}
	for _, call := range found.Calls {
		path := call.Runs.Path
		if path == token.TextNone || filepath.Ext(path) == phpExtension || slices.Contains(paths, path) || !m.isFile(path) {
			continue
		}
		if _, below := hostfs.Within(m.project.Autoload.VendorDir(), path); below {
			continue
		}
		text, err := hostfs.ReadString(m.project.Host.FS, path)
		if err != nil {
			return nil, hostfs.ReadError(path, err)
		}
		if strings.Contains(text, token.TextOpenTag) {
			paths = append(paths, path)
		}
	}
	return paths, nil
}

// read finds what a composer.json has Composer run. The names of the objects that a text is in, from
// the outermost on, tell what it is for.
func (m manifest) read(path, src string, found *calling.Found) error {
	read := jsontext.NewDecoder(strings.NewReader(src))
	var within []string
	for depth := 0; ; {
		from := uint32(read.InputOffset())
		tok, err := read.ReadToken()
		if err != nil {
			return parser.FileError(path, err)
		}
		in, length := read.StackIndex(read.StackDepth())
		if tok.Kind() == jsontext.KindString && in == jsontext.KindBeginObject && length%2 == 1 {
			within = append(within[:depth-1], tok.String())
			continue
		}
		switch tok.Kind() {
		case jsontext.KindBeginObject:
			depth++
			within = append(within, token.TextNone)
		case jsontext.KindEndObject:
			depth--
			within = within[:depth]
		case jsontext.KindString:
			from += uint32(strings.IndexByte(src[from:], quote)) + 1
			m.entry(within, tok.String(), ast.Span{Start: from, End: uint32(read.InputOffset()) - 1}, found)
		}
		if depth == 0 && read.StackDepth() == 0 {
			return nil
		}
	}
}

func (m manifest) entry(within []string, text string, at ast.Span, found *calling.Found) {
	file := func(kind calling.Kind) {
		found.Run(calling.Call{Kind: kind, Runs: calling.Target{Path: m.path(text)}, At: at})
	}
	switch key := within[0]; {
	case key == keyScripts && len(within) == 2:
		m.script(within[1], text, at, found)
	case key == keyBin && len(within) == 1:
		file(calling.Script)
	case (key == keyAutoload || key == keyAutoloadDev) && len(within) == 2 && within[1] == keyFiles:
		file(calling.File)
	case key == keyExtra && len(within) == 2 && within[1] == keyClass:
		found.Run(calling.Call{Kind: calling.Script, Runs: calling.Target{Class: text, Method: token.TextConstructor}, At: at})
	}
}

// script reads one line of a script, which is a method, the class of a command, or a line for the shell.
func (m manifest) script(event, line string, at ast.Span, found *calling.Found) {
	run := func(target calling.Target) {
		found.Run(calling.Call{Kind: calling.Script, On: calling.Subject{Name: event}, Runs: target, At: at})
	}
	words := strings.Fields(line)
	if len(words) == 1 && !strings.HasPrefix(line, referTo) && !strings.Contains(line, string(filepath.Separator)) {
		target, ok := calling.Method(line, token.TextNone)
		if ok && target.Method != token.TextNone {
			run(target)
			return
		}
		if strings.Contains(line, token.TextNamespaceSeparator) {
			for _, method := range append(strings.Fields(commandMethods), token.TextConstructor) {
				run(calling.Target{Class: target.Class, Method: method})
			}
			return
		}
	}
	for _, word := range words {
		word = strings.Trim(word, wordQuotes)
		if word == token.TextNone || strings.HasPrefix(word, optionStart) || strings.HasPrefix(word, referTo) || word == pathOfPHP {
			continue
		}
		if path := m.path(word); m.isFile(path) {
			run(calling.Target{Path: path})
		}
	}
}

func (m manifest) path(text string) string {
	if filepath.IsAbs(text) {
		return filepath.Clean(text)
	}
	return filepath.Join(m.project.Autoload.Dir(), filepath.FromSlash(text))
}

func (m manifest) isFile(path string) bool {
	f, err := m.project.Host.FS.Open(hostfs.Name(path))
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	return err == nil && info.Mode().IsRegular()
}
