package config_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/codextest"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/internal/readmetest"
	"github.com/stubbedev/phpkit/names"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/laravel/config"
	"github.com/stubbedev/phpkit/plugins/laravel/discovery"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/token"
	"github.com/stubbedev/phpkit/types"
)

const (
	appNames         = "app cached edges open"
	askingSource     = "testdata/asking/main.go"
	askingGolden     = "testdata/asking.txt"
	askedApp         = "app"
	askedKeys        = "alpha.shared app.name alpha.nested computed.value"
	appsDir          = "testdata"
	goldenSuffix     = ".txt"
	packagesGlob     = "packages/*"
	appDir           = "testdata/app"
	appGolden        = "testdata/app.txt"
	frameworkDir     = "laravel/framework"
	providerLine     = "provider %s\n"
	entryLine        = "%s is %d %s: %s\n"
	frameworks       = "../../../testdata/frameworks/vendor"
	composerDir      = "composer"
	installedFile    = "installed.json"
	vendorEnv        = "COMPOSER_VENDOR_DIR="
	homeEnv          = composer.HomeEnv + "="
	bootScript       = "testdata/boot.php"
	servicesCache    = "services.php"
	bootFailed       = "%s: %v\n%s"
	keyWrong         = "%s is %s in PHP and is read as %s"
	keyExtra         = "%s is not there in PHP and is read as %s"
	dot              = "."
	classMapFile     = "autoload_classmap.php"
	psr4File         = "autoload_psr4.php"
	filesFile        = "autoload_files.php"
	rulesStart       = "return array(\n"
	prefixRule       = "    '%s' => array('%s'),\n"
	fileRule         = "    '%s' => '%s',\n"
	escapedSeparator = `\\`
	fileMode         = 0o644
	dirMode          = 0o755
	placeLine        = "  at %s:%d-%d\n"
	openLine         = "open %q %s %s %s %q later %t at %s:%d-%d\n"
	openMark         = " or another"
)

// vendor gives the packages of the frameworks with an autoloader that knows the application
// too.
func vendor(t *testing.T, rules composer.RootRules) string {
	t.Helper()
	from, err := filepath.Abs(frameworks)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, composerDir), dirMode); err != nil {
		t.Fatal(err)
	}
	for _, below := range []string{token.TextNone, composerDir} {
		entries, err := os.ReadDir(filepath.Join(from, below))
		if errors.Is(err, fs.ErrNotExist) {
			t.Skip(err)
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if name := filepath.Join(below, e.Name()); e.Name() != composerDir && e.Name() != psr4File && e.Name() != filesFile {
				if err := os.Symlink(filepath.Join(from, name), filepath.Join(dir, name)); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	var prefixes, files strings.Builder
	for _, rule := range rules.Autoload.PSR4 {
		fmt.Fprintf(&prefixes, prefixRule, strings.ReplaceAll(rule.Prefix, token.TextNamespaceSeparator, escapedSeparator), rule.Dirs[0])
	}
	for _, file := range rules.Autoload.Files {
		fmt.Fprintf(&files, fileRule, file, file)
	}
	for name, added := range map[string]string{psr4File: prefixes.String(), filesFile: files.String()} {
		src, err := os.ReadFile(filepath.Join(from, composerDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, composerDir, name), []byte(strings.Replace(string(src), rulesStart, rulesStart+added, 1)), fileMode); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// environment gives the absolute path of an application, and the variables that let Composer find
// the packages of the frameworks for it.
func environment(t *testing.T, dir string) (root string, env []string) {
	t.Helper()
	root, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	host := composer.OSHost()
	home := homeEnv + t.TempDir()
	host.Environ = composer.Environ([]string{home})
	_, rules, err := composer.LocateRules(host, root)
	if err != nil {
		t.Fatal(err)
	}
	return root, []string{home, vendorEnv + vendor(t, rules)}
}

func read(t *testing.T, dir string) (*config.Config, string) {
	t.Helper()
	root, env := environment(t, dir)
	host := composer.OSHost()
	host.Environ = composer.Environ(env)
	p, err := plugins.Read(project.Root{Host: host, Dir: root, Version: token.Latest})
	if err != nil {
		t.Fatal(err)
	}
	packages, err := filepath.Glob(filepath.Join(root, packagesGlob))
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range packages {
		p.Packages = append(p.Packages, composer.Package{Name: filepath.Base(dir), Dir: dir})
	}
	c, err := config.Read(p)
	if err != nil {
		t.Fatal(err)
	}
	return c, root
}

var apps = strings.Fields(appNames)

func TestRead(t *testing.T) {
	for _, app := range apps {
		t.Run(app, func(t *testing.T) {
			golden.Check(t, filepath.Join(appsDir, app+goldenSuffix), told(t, filepath.Join(appsDir, app)))
		})
	}
}

func told(t *testing.T, dir string) string {
	c, root := read(t, dir)
	rel := func(path string) string {
		out, _ := filepath.Rel(root, path)
		return filepath.ToSlash(out)
	}
	below := func(v fmt.Stringer) string { return strings.ReplaceAll(v.String(), root, token.TextNone) }
	var b strings.Builder
	for _, class := range c.Providers() {
		fmt.Fprintf(&b, providerLine, class)
	}
	for e := range c.Entries() {
		places := c.Places(e.Key)
		if !slices.ContainsFunc(places, func(p config.Place) bool { return !strings.Contains(p.Path, frameworkDir) }) {
			continue
		}
		mark := token.TextNone
		if c.MayChange(e.Key) != config.Kept {
			mark = openMark
		}
		fmt.Fprintf(&b, entryLine, e.Key, e.Is, below(e.Value)+mark, below(c.Type(e.Key)))
		for _, p := range places {
			fmt.Fprintf(&b, placeLine, rel(p.Path), p.Span.Start, p.Span.End)
		}
	}
	for _, o := range c.Open() {
		fmt.Fprintf(&b, openLine, o.Key, o.Use.Kind, o.Use.Class, o.Use.Name, o.Use.Why, o.Later, rel(o.Path), o.Span.Start, o.Span.End)
	}
	return b.String()
}

// TestReadmeQuestionRuns runs a program of which the README shows the function that asks something.
func TestReadmeQuestionRuns(t *testing.T) {
	readmetest.ShowsQuestions(t, askingSource)
	root, env := environment(t, filepath.Join(appsDir, askedApp))
	out := readmetest.Run(t, env, askingSource, append([]string{root}, strings.Fields(askedKeys)...)...)
	golden.Check(t, askingGolden, strings.NewReplacer(root, askedApp, phpref.Root()+token.TextPathSeparator, token.TextNone).Replace(out))
}

// TestReadAsLaravelBoots compares what is read with config()->all() of the application that
// Laravel itself boots.
func TestReadAsLaravelBoots(t *testing.T) {
	php := phpref.ImagePHP(t)
	for _, app := range apps {
		t.Run(app, func(t *testing.T) { compareBooted(t, php, filepath.Join(appsDir, app)) })
	}
}

func compareBooted(t *testing.T, php phpref.PHP, dir string) {
	t.Helper()
	c, root := read(t, dir)
	autoload, err := filepath.Abs(frameworks)
	if err != nil {
		t.Fatal(err)
	}
	var stderr strings.Builder
	cmd := exec.Command(php.Command[0], bootScript, root, autoload, filepath.Join(t.TempDir(), servicesCache))
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf(bootFailed, bootScript, err, stderr.String()+string(out))
	}
	src := string(out)
	tree, err := parser.Parse(src, token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	all, ok := consteval.Prepare(tree, src, names.Resolve(tree, src)).Run(consteval.Options{})
	if !ok || !all.Known() {
		t.Fatalf(bootFailed, bootScript, tree.Err(bootScript, src), src)
	}
	for _, item := range all.Items().All() {
		key, _ := item.Key.StringCast()
		compare(t, c, key, item.Value)
	}
	for e := range c.Entries() {
		if e.Is != discovery.Present || c.MayChange(e.Key) != config.Kept {
			continue
		}
		at := all
		for key := range strings.SplitSeq(e.Key, dot) {
			if at, ok = at.Lookup(key); !ok {
				t.Errorf(keyExtra, e.Key, e.Value)
				break
			}
		}
	}
}

func compare(t *testing.T, c *config.Config, key string, booted consteval.Value) {
	t.Helper()
	e := c.Get(key)
	checker := types.NewChecker(codextest.NewBuilder(t, nil, token.Latest).Codebase)
	if of, scalar := types.NewArena().ScalarLiteral(booted); scalar {
		if told := c.Type(key); !told.IsNil() && !checker.Contains(told, of) {
			t.Errorf(keyWrong, key, of, told)
		}
	}
	if e.Is == discovery.Unknown || e.Value.Kind() == consteval.Unknown || c.MayChange(key) != config.Kept {
		return
	}
	if booted.Kind() != consteval.Array || e.Value.Kind() != consteval.Array || e.Is == discovery.Missing {
		if e.Is == discovery.Missing || booted.String() != e.Value.String() {
			t.Errorf(keyWrong, key, booted, e.Value)
		}
		return
	}
	for _, item := range booted.Items().All() {
		if below, ok := item.Key.StringCast(); ok {
			compare(t, c, key+dot+below, item.Value)
		}
	}
}
