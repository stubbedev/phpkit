package laravel

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/plugins/laravel/blade"
	"github.com/stubbedev/phpkit/token"
)

const (
	livewire          = `Livewire\Component`
	livewireOn        = `Livewire\Attributes\On`
	livewireHooks     = "mount hydrate* dehydrate* boot* render updat* rendering rendered exception rules messages validationAttributes"
	livewireListeners = "listeners getListeners"
	livewireEvents    = "dispatch emit emitSelf emitUp"
	livewireEventsTo  = "dispatchTo emitTo"
	livewireUpdates   = "updating updated"
	livewirePart      = `\Livewire\`
	livewireDir       = "/livewire/"
	eventArgument     = "event"
	// viewMarks are between the words of the path of a view.
	viewMarks = "-_./"

	wireMark = "wire:"
	// wirePattern is of <button wire:click.prevent="save(1)">: what it is for and the method or property.
	wirePattern    = `wire:([a-z]+)[\w.:-]*\s*=\s*["']\s*([A-Za-z_]\w*)`
	wireObject     = `\$wire\.([A-Za-z_]\w*)\s*\(`
	wireDispatch   = `\$dispatch(?:Self|To)?\(\s*["']([^"']+)["']`
	wireModel      = "model"
	wireObjectAt   = "$wire"
	wireDispatchAt = "$dispatch"
)

var (
	wired           = regexp.MustCompile(wirePattern)
	wiredObject     = regexp.MustCompile(wireObject)
	wiredDispatches = regexp.MustCompile(wireDispatch)
)

func mayWire(path, src string) bool {
	return strings.HasSuffix(path, blade.Extension) && (strings.Contains(src, wireMark) || strings.Contains(src, wireObjectAt) || strings.Contains(src, wireDispatchAt))
}

// readWired finds what the attributes of Livewire in a view run of the component that it is of.
func readWired(in calling.Reading, found *calling.Found) {
	for _, at := range wired.FindAllStringSubmatchIndex(in.Src, -1) {
		name := ast.Span{Start: uint32(at[4]), End: uint32(at[5])}
		methods := []string{name.Text(in.Src)}
		if in.Src[at[2]:at[3]] == wireModel {
			property := recased(methods[0], token.UpperASCII)
			methods = nil
			for _, hook := range list(livewireUpdates) {
				methods = append(methods, hook, hook+property)
			}
		}
		for _, method := range methods {
			wiredTo(in, method, name, found)
		}
	}
	for _, at := range wiredObject.FindAllStringSubmatchIndex(in.Src, -1) {
		name := ast.Span{Start: uint32(at[2]), End: uint32(at[3])}
		wiredTo(in, name.Text(in.Src), name, found)
	}
	for _, at := range wiredDispatches.FindAllStringSubmatchIndex(in.Src, -1) {
		name := ast.Span{Start: uint32(at[2]), End: uint32(at[3])}
		found.Trigger(calling.Trigger{Kind: calling.Event, On: calling.Subject{Name: name.Text(in.Src)}, At: name})
	}
}

// wiredTo runs a method of the component that the view has the name of, or that is in the same file.
// Where there is none, it may be of any component that has it.
func wiredTo(in calling.Reading, method string, at ast.Span, found *calling.Found) {
	var possible []calling.Target
	run := func(target calling.Target, certainty calling.Certainty) {
		found.Run(calling.Call{Kind: calling.Route, Runs: target, At: at, Certainty: certainty})
	}
	sure := false
	for class := range in.Scan.Classes() {
		if k, ok := in.Class(class.Name()); ok && k.Extends(livewire) {
			if look, ok := k.Method(method); ok {
				run(calling.Target{Class: k.Name(), Method: look.Name()}, calling.Certain)
				sure = true
			}
		}
	}
	classes, _ := in.Declared.Having(method)
	view := componentOfView(in.Scan.Path())
	for _, k := range classes {
		if !k.Extends(livewire) {
			continue
		}
		look, _ := k.Method(method)
		target := calling.Target{Class: k.Name(), Method: look.Name()}
		if _, name, ok := strings.Cut(k.Name(), livewirePart); ok && strings.EqualFold(strings.ReplaceAll(name, token.TextNamespaceSeparator, token.TextNone), view) {
			run(target, calling.Certain)
			sure = true
			continue
		}
		possible = append(possible, target)
	}
	if sure {
		return
	}
	for _, target := range possible {
		run(target, calling.Possible)
	}
}

// componentOfView gives the name of the component of livewire/admin/user-list.blade.php without what
// is between its words, as adminuserlist.
func componentOfView(path string) string {
	_, name, ok := strings.Cut(filepath.ToSlash(path), livewireDir)
	if !ok {
		return token.TextNone
	}
	name = strings.TrimSuffix(name, blade.Extension)
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(viewMarks, r) {
			return -1
		}
		return r
	}, name)
}
