package consteval_test

import (
	"testing"

	"github.com/stubbedev/phpkit/consteval"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/constevaltest"
)

const (
	platformCases = "platform.txt"
	unixName      = "unix"
	windowsName   = "windows"
	errPlatform   = "%s %s = %s, want %s"
	errPlatformOf = "unknown platform %q"
)

var platforms = map[string]consteval.Platform{unixName: consteval.Unix, windowsName: consteval.Windows}

func TestPlatformConstants(t *testing.T) {
	for _, c := range casefile.Fixed(t, platformCases, 3) {
		platform, name, want := c[0], c[1], c[2]
		p, ok := platforms[platform]
		if !ok {
			t.Fatalf(errPlatformOf, platform)
		}
		got := unknown
		if v, ok := p.Constant(name); ok {
			got = constevaltest.Show(v)
		}
		if got != want {
			t.Errorf(errPlatform, platform, name, got, want)
		}
	}
}
