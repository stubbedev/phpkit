package session

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"sync"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/codex"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/token"
)

// ErrOutdated is given for a state of a project in which more changed than its code: what the plugins read, which files are
// analysed, or what Composer installed.
var ErrOutdated = errors.New(msgOutdated)

// Reopened is a project that goes on from a state, with its graph and what its files became to those that rested on them.
type Reopened struct {
	Session *Session
	Graph   *Graph
	Change  Change
}

// Reopen opens a project that Graph.Store or Session.Store wrote, and has it take in that something is another now at the paths, as
// hostfs.Since.Changed gives them, and of these the relisted, as Relisted does. Only what rests on that is read again. The project and its graph answer as those that Open
// gives, and refer to data, which has to begin at a multiple of 8 bytes, may be read-only, and must stay as it is. The
// identity is that of the state, and the plugins and the configuration have to be those that it was made with. The error is
// ErrNotStored for a state as that of OpenStored is, which has to be as it was written for this too, and ErrOutdated for a project that has to be opened anew.
func Reopen(data []byte, identity string, changed, relisted []string, root project.Root, cfg analyzer.Config, use ...plugins.Plugin) (*Reopened, error) {
	of, err := stateOf(data, identity)
	if err != nil {
		return nil, err
	}
	var before kept
	var unknown error
	restored := make(chan struct{})
	var opened *opening
	var failed error
	var beginning sync.WaitGroup
	beginning.Go(func() {
		opened, failed = begin(root, cfg, use, func() (kept, error) {
			<-restored
			return before, unknown
		})
	})
	known := of.known.restoring()
	if before, unknown = restoreKept(known, root.Version); unknown == nil {
		before.sources, before.passed, before.found = listsOf(known, changed)
	}
	close(restored)
	var r *reopening
	if unknown == nil {
		r, err = of.reopening(known, root.Version)
	}
	beginning.Wait()
	if err := cmp.Or(unknown, failed, err); err != nil {
		return nil, err
	}
	s, g := opened.session, r.of
	g.ofSession(s)
	stale, err := r.reopen(opened, changed, relisted)
	if err != nil {
		return nil, err
	}
	set, err := stale.read(opened.fsys)
	if err != nil {
		return nil, fmt.Errorf(errScan, root.Dir, err)
	}
	s.readNeeding(r.needing)
	change, err := s.update(set, stale.gone, factsAnew(r.facts, s.facts))
	if err != nil {
		return nil, err
	}
	g.Update(change)
	return &Reopened{Session: s, Graph: g, Change: change}, nil
}

// listsOf gives the files of the project, unless a change of something else may have brought others, and of those that did not
// change the ones that nobody has to look into again, as nothing in them was of interest, and what was found in the others.
func listsOf(known *restoring, changed []string) (sources []string, passed map[string]struct{}, found map[findingsOf][]byte) {
	sections := known.sections[len(known.sections)-codeSections-listSections:]
	listed, passedOver := memory.BorrowSlice[uint32](sections[0]), memory.BorrowSlice[uint32](sections[1])
	texts, text := memory.BorrowSlice[storedString](sections[listSections+1]), memory.BorrowString(sections[listSections+2])
	pathOf := func(number uint32) string {
		of := texts[number]
		return text[of.at:][:of.length]
	}
	sources, passed = make([]string, len(listed)), make(map[string]struct{}, len(passedOver))
	for i, number := range listed {
		sources[i] = pathOf(number)
	}
	for _, number := range passedOver {
		passed[pathOf(number)] = struct{}{}
	}
	records, data := memory.BorrowSlice[storedFound](sections[2]), sections[3]
	found = make(map[findingsOf][]byte, len(records))
	for _, of := range records {
		found[findingsOf{pathOf(of.path), pathOf(of.by)}] = cut(&data, of.length)
	}
	others := make(map[string]struct{}, len(changed))
	for _, path := range changed {
		others[path] = struct{}{}
	}
	maps.DeleteFunc(found, func(of findingsOf, _ []byte) bool {
		_, other := others[of.path]
		return other
	})
	for _, path := range changed {
		delete(passed, path)
		if _, has := slices.BinarySearch(sources, path); !has {
			sources = nil
		}
	}
	if len(sources) == 0 {
		return nil, passed, found
	}
	return sources, passed, found
}

// reopening restores what needs no session.
func (s *state) reopening(known *restoring, version token.Version) (*reopening, error) {
	g := newGraph()
	g.restore(known)
	g.joinsAnew = !s.graphed
	files, err := restoreFiles(known, g.codes.names.all, version)
	if err := errors.Join(err, known.err); err != nil {
		return nil, fmt.Errorf(errStored, err)
	}
	return &reopening{of: g, names: g.codes.names.all, files: files, more: s.work.restoring(), made: map[string]uint64{}, facts: map[codex.Fact]uint64{}}, nil
}

// reopen has the session and the graph know what the state does, and tells what of that is no more as it was.
func (r *reopening) reopen(opened *opening, changed, relisted []string) (*stale, error) {
	s := opened.session
	var declaring sync.WaitGroup
	declaring.Go(func() { r.files.give(s.index, s.codebase) })
	r.files.find()
	r.bodies(s, r.files)
	stale, err := opened.stale(s, r.files, changed, relisted)
	if err == nil && !maps.Equal(r.made, s.seen.sums()) {
		err = ErrOutdated
	}
	if err == nil {
		r.graph(r.of)
	}
	declaring.Wait()
	if err != nil {
		return nil, err
	}
	if !r.files.supplyAgain(s, opened.added) {
		return nil, ErrOutdated
	}
	scans := make([]*codex.File, len(r.files.versions))
	for i, of := range r.files.versions {
		scans[i] = of.Scan
	}
	s.codebase.GoOn(scans, r.told)
	for _, src := range opened.added.declared {
		s.declared[src.Path] = src.Src
	}
	s.templates.aliases = aliasesOf(s.codebase, opened.added.aliases)
	s.renewAnalyzers()
	r.of.nameTemplates()
	return stale, r.more.err
}

// reopening takes the work of a state.
type reopening struct {
	of    *Graph
	names []string
	files *restoredFiles
	more  *restoring
	// told is what the codebase is to compare changes with, once it has all files.
	told codex.Answers
	// needing are the templates that need names of others.
	needing []string
	// made are the sums of what the plugins made of the files.
	made map[string]uint64
	// facts are the sums of those that the plugins told.
	facts map[codex.Fact]uint64
}

func (r *reopening) texts(of []uint32) []string {
	texts := make([]string, len(of))
	for i, name := range of {
		texts[i] = r.names[name]
	}
	return texts
}

// bodies takes what the session knows of the files that it analyses.
func (r *reopening) bodies(s *Session, files *restoredFiles) {
	bodies, asks, texts := restore[storedBody](r.more), restoreAsks(r.more), r.more.bytes()
	held, paths := make([]body, len(bodies)), make([]string, len(bodies))
	s.files, s.at = slices.Grow(s.files, len(bodies)), make(map[string]uint32, len(bodies))
	for i, of := range bodies {
		path := r.names[of.path]
		paths[i] = path
		is := files.at[hostfs.Key(path)]
		held[i].packed, held[i].broken, held[i].template, held[i].in = packedText{cut(&texts, of.packed), of.length}, files.broken[is], of.is.has(isTemplate), s.templates
		s.hold(file{path: path, scan: files.versions[is].Scan, asks: asks.ofFile(of.asks), body: &held[i]})
		key := hostfs.Key(path)
		if of.is.has(namesNone) {
			s.names.code[key] = fileNames{}
		}
		if of.is.has(needsNames) {
			r.needing = append(r.needing, path)
		}
	}
	s.listed.Store(s.listingOf(paths))
	extended := restoreAsks(r.more)
	s.extended = extended.next(uint32(len(extended.of)), uint32(len(extended.own)))
	inferred := r.more.bytes()
	s.config.Inferences = analyzer.InferencesFrom(inferred, files.scan)
	for _, ring := range s.asked.all() {
		ring.kept = restoreGroups[uint32](r.more)
	}
	for _, of := range restore[storedAnswer](r.more) {
		r.told.Extended = append(r.told.Extended, codex.ExtendedAnswer{Class: r.names[of.class], Is: of.is != 0})
	}
	for _, of := range restore[storedAnswer](r.more) {
		r.told.Unset = append(r.told.Unset, codex.UnsetAnswer{Class: r.names[of.class], Property: r.names[of.property], Is: of.is != 0})
	}
	r.told.SumsUp = r.sums()
	r.told.BuiltOn = restore[codex.Heir](r.more)
	r.told.BodiesRead = r.texts(restore[uint32](r.more))
	for _, of := range restore[storedRendered](r.more) {
		key := hostfs.Key(r.names[bodies[of.by].path])
		s.renders.named[key] = append(s.renders.named[key], templateName{of.kind, r.names[of.text]})
	}
	for _, of := range restore[storedChecked](r.more) {
		s.names.noteChecked(r.names[of.path], checkedName{of.kind, r.names[of.text]})
	}
	r.codeNames(s.names)
	r.passed(s.renders)
	for _, by := range [...]hostfs.Access{hostfs.Read, hostfs.Look, hostfs.Match} {
		for _, path := range r.texts(restore[uint32](r.more)) {
			s.seen.note(path, by)
		}
	}
	for _, of := range restore[storedMade](r.more) {
		r.made[r.names[of.path]] = of.sum
	}
	for _, of := range restore[storedFact](r.more) {
		r.facts[of.fact] = of.sum
	}
}

// readNeeding reads the parts again of the templates that need names of others.
func (s *Session) readNeeding(templates []string) {
	s.names.mu.Lock()
	defer s.names.mu.Unlock()
	for _, path := range templates {
		// The source of a file of the session is at hand, so nothing is read that could fail.
		_, _ = s.partsOf(path)
	}
}

// graph takes what the graph knows of each file.
func (r *reopening) graph(g *Graph) {
	g.uses.restore(g.uses.all)
	g.subjects.restore(g.subjects.all)
	g.fans.restore(g.fans.all)
	g.known.keys.restore(restore[packedFanKey](r.more))
	known := restore[storedKnown](r.more)
	g.known.known = make([]*fan, len(known))
	none, all := &fan{}, &fan{all: true}
	for i, of := range known {
		switch {
		case of.number != 0:
			g.known.known[i] = g.fans.all[of.number-1]
		case of.all != 0:
			g.known.known[i] = all
		default:
			g.known.known[i] = none
		}
	}
	asked, askedFor := restore[storedRanges](r.more), restore[uint32](r.more)
	for _, of := range asked {
		g.asked[r.names[of.path]] = cut(&askedFor, of.count)
	}
	own, edges := restore[storedRanges](r.more), restore[packedEdge](r.more)
	for _, of := range own {
		g.own[r.names[of.path]] = cut(&edges, of.count)
	}
	for _, path := range r.texts(restore[uint32](r.more)) {
		g.others[path] = struct{}{}
	}
	told, registered, asking, missing := restore[storedTold](r.more), restore[storedRegistered](r.more), restore[packedAsking](r.more), restore[storedMissing](r.more)
	for _, of := range told {
		one := toldFile{asked: cut(&asking, of.asked), acts: of.acts != 0}
		for _, call := range cut(&registered, of.registered) {
			one.registered = append(one.registered, r.registered(g, call))
		}
		for _, call := range cut(&missing, of.missing) {
			t := g.trigger(call.call)
			one.missing = append(one.missing, Call{Location{r.names[call.path], t.At}, t.Kind, t.On, g.codes.at(call.to), t.Certainty})
		}
		g.told[r.names[of.path]] = one
	}
}

func (g *Graph) trigger(t storedTrigger) calling.Trigger {
	return calling.Trigger{Kind: t.kind, On: g.subjects.all[t.on], At: t.at, Certainty: t.certainty}
}

func (r *reopening) registered(g *Graph, of storedRegistered) registeredCall {
	t := g.trigger(of.call)
	runs := calling.Target{Class: r.names[of.class], Method: r.names[of.method], Property: r.names[of.property], Function: r.names[of.function], Path: r.names[of.path], IfAny: of.ifAny != 0}
	call := calling.Call{Kind: t.Kind, On: t.On, Runs: runs, At: t.At, Itself: of.itself != 0, Certainty: t.Certainty}
	if of.leads.is != 0 {
		leads := g.trigger(of.leads)
		call.Leads = &leads
	}
	return registeredCall{call, r.names[of.from], g.codes.at(of.to)}
}

// stale are the files of a state that are others now, and those that are gone.
type stale struct{ changed, gone []string }

func (s *stale) read(fsys fs.FS) ([]plugins.Source, error) {
	set := make([]plugins.Source, len(s.changed))
	for i, path := range s.changed {
		src, err := hostfs.ReadString(fsys, path)
		if err != nil {
			return nil, hostfs.ReadError(path, err)
		}
		set[i] = plugins.Source{Path: path, Src: src}
	}
	return set, nil
}

// stale tells which files are to be read again. The session has those of the state. What changed has to be one of them, one
// that came or went, or a directory that only names some, and none that anything but their code was made of.
func (o *opening) stale(s *Session, files *restoredFiles, changed, relisted []string) (*stale, error) {
	out, there, others := &stale{}, make([]bool, len(files.all)), map[string]struct{}{}
	for _, path := range o.added.sources {
		at, before := files.ofProject(hostfs.Key(path))
		if !before {
			key := hostfs.Key(s.index.Physical(path))
			if at, before = files.ofProject(key); !before {
				others[key] = struct{}{}
				out.changed = append(out.changed, path)
				continue
			}
		}
		there[at] = true
	}
	if slices.ContainsFunc(out.changed, func(path string) bool { return !o.analysed(path) }) {
		return nil, ErrOutdated
	}
	for at, of := range files.all {
		if there[at] || files.isDeclared(of) {
			continue
		}
		if of.analysed == 0 {
			return nil, ErrOutdated
		}
		out.gone = append(out.gone, files.names[of.path])
	}
	for _, path := range changed {
		key := hostfs.Key(s.index.Physical(path))
		at, before := files.ofProject(key)
		_, is := others[key]
		onlyNames := slices.Contains(relisted, path)
		is = is || before && there[at]
		if s.seen.restsOn(path, before && is || onlyNames) {
			return nil, ErrOutdated
		}
		_, analysed := s.at[key]
		switch {
		case before && is && !analysed:
			return nil, ErrOutdated
		case before && is:
			out.changed = append(out.changed, path)
		case !before && !is && !onlyNames && !hostfs.IsDir(o.fsys, path):
			return nil, ErrOutdated
		}
	}
	slices.Sort(out.changed)
	out.changed = slices.Compact(out.changed)
	return out, nil
}
