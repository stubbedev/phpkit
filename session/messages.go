package session

import "errors"

const (
	errDiscover    = "discovering the plugins of %s: %w"
	errScan        = "scanning the sources of %s: %w"
	errDeclare     = "declaring the plugin sources of %s: %w"
	errOpen        = "opening %s: %w"
	errSet         = "setting %s: %w"
	errRemove      = "removing %s: %w"
	errSectionSize = "section %d has %d bytes and not %d"
	errStored      = "opening a stored project: %w"
	errUnpacking   = "unpacking a text of %d bytes: %w"
	errReadAgain   = "reading the tree of %s again: %w"
	errIssues      = "analysing %s: %w"
	errInspect     = "inspecting %s: %w"
	errDocs        = "reading the docblock of %s: %w"
	errSource      = "reading %s: %w"
	errRename      = "renaming %s to %s: %w"
	errRenameAt    = "%w: %s"
	msgOutdated    = "more changed in the project than its code"
	msgNotStored   = "it is no stored state of this project"
	msgNoName      = "it cannot have this name"
	msgNameTaken   = "the name is taken"
	msgNotOurs     = "it is declared outside of the analysed files"
	msgLoad        = "Config.Load or Config.Asked is set, but a session pairs trees with scans itself"
	msgNotAnalysed = "the file is not analysed: it was removed, never set, or excluded by Config.Analysed"
	msgNotAbsolute = "the path is not absolute"
)

var (
	ErrLoad        = errors.New(msgLoad)
	ErrNotAnalysed = errors.New(msgNotAnalysed)
	ErrNotAbsolute = errors.New(msgNotAbsolute)
	// ErrNoName is of a new name that PHP does not allow, ErrNameTaken of one that is, or that
	// would mean something else in one of the files, and ErrNotOurs of a symbol that code
	// outside of the analysed files declares too.
	ErrNoName    = errors.New(msgNoName)
	ErrNameTaken = errors.New(msgNameTaken)
	ErrNotOurs   = errors.New(msgNotOurs)
)
