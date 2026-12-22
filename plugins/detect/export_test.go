package detect

import "github.com/stubbedev/phpkit/composer"

const NumPlugins = numPlugins

func (s Selection) Selected(packages []composer.Package) []Plugin {
	var out []Plugin
	for p := range numPlugins {
		if s.selects(p, packages) {
			out = append(out, p)
		}
	}
	return out
}
