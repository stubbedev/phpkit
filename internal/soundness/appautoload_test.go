package soundness

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/token"
)

const (
	appManifest      = "composer.json"
	composerMaps     = "composer"
	composerRules    = "autoload_psr4.php"
	rulesStart       = "return array(\n"
	ruleOfApp        = "    '%s' => array($baseDir . '/%s'),\n"
	errNoRules       = "%s does not start its rules with %q"
	escapedSeparator = token.TextNamespaceSeparator + token.TextNamespaceSeparator
)

// appFiles is the disk as Composer would leave it for one app: the vendor
// directory the apps share gets the autoload rules of that app.
type appFiles struct {
	fs.FS
	rules string
	mixed fstest.MapFS
}

func (a appFiles) Open(name string) (fs.File, error) {
	if name == a.rules {
		return a.mixed.Open(name)
	}
	return a.FS.Open(name)
}

func filesOf(t *testing.T, root, vendor string) appFiles {
	t.Helper()
	var manifest struct {
		Autoload struct {
			PSR4 map[string]string `json:"psr-4"`
		} `json:"autoload"`
	}
	src, err := os.ReadFile(filepath.Join(root, appManifest))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(src, &manifest); err != nil {
		t.Fatal(err)
	}
	generated := filepath.Join(vendor, composerMaps, composerRules)
	shared, err := os.ReadFile(generated)
	if err != nil {
		t.Fatal(err)
	}
	before, after, ok := strings.Cut(string(shared), rulesStart)
	if !ok {
		t.Fatalf(errNoRules, generated, rulesStart)
	}
	var out strings.Builder
	out.WriteString(before + rulesStart)
	for _, prefix := range slices.Sorted(maps.Keys(manifest.Autoload.PSR4)) {
		dir, err := filepath.Rel(filepath.Dir(vendor), filepath.Join(root, manifest.Autoload.PSR4[prefix]))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&out, ruleOfApp, strings.ReplaceAll(prefix, token.TextNamespaceSeparator, escapedSeparator), filepath.ToSlash(dir))
	}
	out.WriteString(after)
	name := hostfs.Name(generated)
	return appFiles{FS: hostfs.OS(), rules: name, mixed: fstest.MapFS{name: {Data: []byte(out.String())}}}
}
