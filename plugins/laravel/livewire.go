package laravel

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/codex"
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

	// wireTag is of <livewire:counter /> and @livewire('counter'), or @livewire($name).
	wireTag     = `<livewire:([\w.:-]+)|@livewire\(\s*(?:["']([^"']+)["']|([^"'\s]))`
	wireOwn     = `\$this->([A-Za-z_]\w*)`
	wireTagMark = "livewire"
	// livewireBefore stands before the name of a component of Livewire, as a component of Blade may have
	// the same one.
	livewireBefore     = wireTagMark + ":"
	livewireClasses    = `Livewire\`
	livewireOldClasses = `Http\Livewire\`
	livewireRender     = "render"
	livewireShown      = "mount boot* render rendering rendered dehydrate*"
	livewireActs       = "boot* hydrate* dehydrate* render rendering rendered"
	wireMark           = "wire:"
	thisArrow          = token.TextThis + token.TextObjectOperator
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
	wiredTags       = regexp.MustCompile(wireTag)
	wiredOwn        = regexp.MustCompile(wireOwn)
)

func mayWire(path, src string) bool {
	return strings.HasSuffix(path, blade.Extension) && (strings.Contains(src, wireMark) || strings.Contains(src, wireTagMark) || strings.Contains(src, thisArrow) || strings.Contains(src, wireObjectAt) || strings.Contains(src, wireDispatchAt))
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
	for _, at := range wiredTags.FindAllStringSubmatchIndex(in.Src, -1) {
		tagged(in, at, found)
	}
	for _, at := range wiredOwn.FindAllStringSubmatchIndex(in.Src, -1) {
		name := ast.Span{Start: uint32(at[2]), End: uint32(at[3])}
		wiredTo(in, name.Text(in.Src), name, found)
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
	hooks := func(k codex.Class) {
		for _, hook := range each(livewireActs).Of(k) {
			run(calling.Target{Class: k.Name(), Method: hook}, calling.Certain)
		}
	}
	for _, k := range classes {
		if !k.Extends(livewire) {
			continue
		}
		look, _ := k.Method(method)
		target := calling.Target{Class: k.Name(), Method: look.Name()}
		if isComponent(k.Name(), view) {
			run(target, calling.Certain)
			hooks(k)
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
	return unmarked(strings.TrimSuffix(name, blade.Extension))
}

// isComponent tells whether a class of the project is the component of a name without its marks.
func isComponent(class, name string) bool {
	_, below, ok := strings.Cut(class, livewirePart)
	return ok && strings.EqualFold(strings.ReplaceAll(below, token.TextNamespaceSeparator, token.TextNone), name)
}

// wiredName gives where a match of wiredTags has the name of a component, if that is not computed.
func wiredName(at []int) (ast.Span, bool) {
	for i := 2; i <= 4; i += 2 {
		if at[i] >= 0 {
			return ast.Span{Start: uint32(at[i]), End: uint32(at[i+1])}, true
		}
	}
	return ast.Span{}, false
}

// tagged runs what shows a component. Of a name that is computed any may be shown.
func tagged(in calling.Reading, at []int, found *calling.Found) {
	span := ast.Span{Start: uint32(at[0]), End: uint32(at[1])}
	name := token.TextNone
	if written, ok := wiredName(at); ok {
		name = written.Text(in.Src)
	}
	known := false
	if name != token.TextNone {
		classes, _ := in.Declared.Having(livewireRender)
		for _, k := range classes {
			if !k.Extends(livewire) || !isComponent(k.Name(), unmarked(name)) {
				continue
			}
			known = true
			for _, method := range each(livewireShown).Of(k) {
				found.Run(calling.Call{Kind: calling.Template, Runs: calling.Target{Class: k.Name(), Method: method}, At: span})
			}
		}
	}
	if !known {
		found.Miss(calling.Gap{Kind: calling.Template, At: span, Why: analyzer.UnknownName, Class: livewire})
	}
}

// unmarked gives a name without the marks between its words.
func unmarked(name string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(viewMarks, r) {
			return -1
		}
		return r
	}, name)
}
