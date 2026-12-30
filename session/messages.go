package session

import "errors"

const (
	errDiscover    = "discovering the plugins of %s: %w"
	errScan        = "scanning the sources of %s: %w"
	errDeclare     = "declaring the plugin sources of %s: %w"
	errOpen        = "opening %s: %w"
	errSet         = "setting %s: %w"
	errRemove      = "removing %s: %w"
	errRelease     = "releasing what %s held: %w"
	errIssues      = "analysing %s: %w"
	errInspect     = "inspecting %s: %w"
	msgLoad        = "Config.Load or Config.Asked is set, but a session pairs trees with scans itself"
	msgNotAnalysed = "the file is not analysed: it was removed, never set, or excluded by Config.Analysed"
	msgNotAbsolute = "the path is not absolute"
)

var (
	ErrLoad        = errors.New(msgLoad)
	ErrNotAnalysed = errors.New(msgNotAnalysed)
	ErrNotAbsolute = errors.New(msgNotAbsolute)
)
