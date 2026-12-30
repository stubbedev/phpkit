package laravel

import (
	"io/fs"
	"path/filepath"

	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/laravel/blade"
	"github.com/stubbedev/phpkit/plugins/naming"
)

// templates tells which files are those of Blade, of which the views of the project are analysed.
func (app *App) templates(fsys fs.FS, custom blade.Custom) ([]plugins.Template, error) {
	views, err := naming.Listing(fsys, filepath.Join(app.installed.Autoload.Dir(), resourcesDir, viewsDir), blade.Extension)()
	if err != nil {
		return nil, err
	}
	return []plugins.Template{
		{Is: func(path string) bool { return hostfs.HasSuffix(path, blade.Extension) }, Lex: blade.Lexer(custom), Files: views},
		{Is: func(path string) bool { return path == blade.Path }, Lex: blade.DeclarationLexer},
	}, nil
}
