package composer

const (
	ManifestFile     = ManifestName
	VendorDir        = defaultVendorDir
	BinDir           = defaultVendorDir + slash + defaultBinDir
	GeneratedDir     = generatedDir
	PSR4File         = psr4File
	PSR0File         = psr0File
	ClassMapFile     = classMapFile
	FilesFile        = filesFile
	IncludePathsFile = includePathsFile
	RealFile         = realFile
	InstalledFile    = installedFile
	GlobalConfigFile = globalConfigFile
	AuthFile         = authFile
	ManifestEnv      = manifestEnv
	EnvAssign        = envAssign
)

const PharScheme = pharScheme

func ScansRules(src string) bool {
	s, ok := scanEntries(src)
	if !ok {
		return false
	}
	_, ok = s.rules(&baseDirs{})
	return ok
}

func ScansFiles(src string) bool {
	s, ok := scanEntries(src)
	if !ok {
		return false
	}
	_, ok = s.files(&baseDirs{})
	return ok
}

func (a *Autoload) ScannedClasses() int { return len(a.classTable.entries) }
