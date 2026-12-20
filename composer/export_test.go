package composer

const (
	ManifestFile     = defaultManifest
	VendorDir        = defaultVendorDir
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

func (a *Autoload) ScannedClasses() int { return len(a.classTable.entries) }
