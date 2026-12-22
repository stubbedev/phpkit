package session

import "errors"

const (
	errPackages    = "reading the installed packages of %s: %w"
	errDiscover    = "discovering the frameworks of %s: %w"
	errScan        = "scanning the sources of %s: %w"
	errDeclare     = "declaring the framework sources of %s: %w"
	errOpen        = "opening %s: %w"
	errSet         = "setting %s: %w"
	errRemove      = "removing %s: %w"
	errIssues      = "analysing %s: %w"
	errInspect     = "inspecting %s: %w"
	msgLoad        = "Config.Load is set, but a session pairs trees with scans itself"
	msgNotAnalysed = "the file is not analysed: it was removed, never set, or excluded by Config.Analysed"
	msgNotAbsolute = "the path is not absolute"
)

var (
	ErrLoad        = errors.New(msgLoad)
	ErrNotAnalysed = errors.New(msgNotAnalysed)
	ErrNotAbsolute = errors.New(msgNotAbsolute)
)
