package session_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	memory "github.com/stubbedev/memory-go"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/hostfs"
	"github.com/stubbedev/phpkit/internal/casefile"
	"github.com/stubbedev/phpkit/internal/golden"
	"github.com/stubbedev/phpkit/plugins"
	"github.com/stubbedev/phpkit/plugins/all"
	"github.com/stubbedev/phpkit/project"
	"github.com/stubbedev/phpkit/session"
	"github.com/stubbedev/phpkit/token"
)

const (
	stateFile            = "state"
	routedProject        = "../plugins/laravel/testdata/routed"
	namingSteps          = "namingsteps.txt"
	attributedProject    = "../plugins/symfony/testdata/calls"
	passedSteps          = "passedsteps.txt"
	emptySteps           = "emptysteps.txt"
	modelledProject      = "../plugins/laravel/testdata/calls/eloquent_calls"
	keptSteps            = "keptsteps.txt"
	madeSteps            = "madesteps.txt"
	consoleProject       = "../plugins/symfony/testdata/app"
	consoleKeptSteps     = "consolekeptsteps.txt"
	consoleMadeSteps     = "consolemadesteps.txt"
	twigProject          = "../plugins/twig/testdata/app"
	doctrineProject      = "../plugins/doctrine/testdata/calls"
	doctrineKeptSteps    = "doctrinekeptsteps.txt"
	doctrineMadeSteps    = "doctrinemadesteps.txt"
	wordpressProject     = "../plugins/wordpress/testdata/calls"
	wordpressKeptSteps   = "wordpresskeptsteps.txt"
	wordpressMadeSteps   = "wordpressmadesteps.txt"
	cakePHPProject       = "testdata/frameworks/cakephp"
	cakePHPKeptSteps     = "cakephpkeptsteps.txt"
	cakePHPMadeSteps     = "cakephpmadesteps.txt"
	codeIgniterProject   = "testdata/frameworks/codeigniter"
	codeIgniterKeptSteps = "codeigniterkeptsteps.txt"
	codeIgniterMadeSteps = "codeignitermadesteps.txt"
	yiiProject           = "testdata/frameworks/yii"
	yiiKeptSteps         = "yiikeptsteps.txt"
	yiiMadeSteps         = "yiimadesteps.txt"
	drupalProject        = "testdata/frameworks/drupal"
	drupalKeptSteps      = "drupalkeptsteps.txt"
	drupalMadeSteps      = "drupalmadesteps.txt"
	magentoProject       = "../plugins/magento/testdata/calls"
	magentoKeptSteps     = "magentokeptsteps.txt"
	passingSteps         = "passingsteps.txt"
	passingFound         = "testdata/passing.txt"
	checkingSteps        = "checkingsteps.txt"
	checkingFound        = "testdata/checking.txt"
	supplyingSteps       = "supplyingsteps.txt"
	supplyingFound       = "testdata/supplying.txt"
	twigKeptSteps        = "twigkeptsteps.txt"
	twigMadeSteps        = "twigmadesteps.txt"
	errNoStep            = "%s has no %s"
	mostReopenedFiles    = 4
	errReopenedDiffers   = "%s: the reopened project has\n%s\nand one that is opened has\n%s"
	errRanOnDiffers      = "%s: the project that runs on has\n%s\nand one that is opened has\n%s"
	errRanOn             = "%d of %d changes were taken in by the session that runs"
	msgReopened          = "%d changes were taken in and %d were not"
	errIssuesLeft        = "%s: %s has other issues, and is not among the files that changed:\n%s\nbefore\n%s"
	errReopening         = "%s: %v"
	listedProject        = "testdata/quiet"
	listedDir            = "src"
	listedFile           = "uses.php"
	listedNew            = "more.php"
	symfonyEdited        = "src/Controller/PostController.php"
	twigEdited           = "src/Packing/CachedBundleReader.php"
	bundlesFile          = "bundles.php"
	autoloadFile         = "autoload_psr4.php"
	errOpened            = "changed %v: %v were read"
	namedProject         = "../plugins/symfony/testdata/named"
	scratchDir           = "scratch"
	// settle is longer than files that were written may still count as changing.
	settle     = 60 * time.Millisecond
	errTakenIn = "after %s: %v"
	errListed  = "changed %v: the directory was listed: %t"
)

// reopening keeps a project on the disk while files of it change.
type reopening struct {
	*testing.T
	root project.Root
	// state is the last of the states in dir.
	dir, state string
	states     int
	// issues are those of each file when the state was made.
	issues map[string][]string
	// bare tells that the state has no graph.
	bare bool
	// reopened and outdated count the changes that a state could take in and those that it could not.
	reopened, outdated int
	// running is the session of the last state, and ranOn counts the changes of which it told that it could take them in.
	running *session.Session
	ranOn   int
}

// found analyses all files, and gives what is found in each.
func (r *reopening) found(s *session.Session) map[string][]string {
	r.Helper()
	found := map[string][]string{}
	if err := session.Check(r.Context(), s, func(_, _ string, issues []analyzer.Issue) []string {
		texts := make([]string, len(issues))
		for i := range issues {
			texts[i] = fmt.Sprint(issues[i].Focus(), issues[i].Severity, issues[i].Code, issues[i].Message())
		}
		return texts
	}, func(path string, texts []string) { found[path] = texts }); err != nil {
		r.Fatal(err)
	}
	return found
}

// store keeps the project, and each other time only its session. Windows lets nothing take the place of the last state
// while that is read.
func (r *reopening) store(s *session.Session, g *session.Graph) {
	r.Helper()
	r.bare = !r.bare
	r.running = s
	r.states++
	r.state = filepath.Join(r.dir, fmt.Sprint(stateFile, r.states))
	f, err := os.Create(r.state)
	if err != nil {
		r.Fatal(err)
	}
	if r.bare {
		err = s.Store(f, storedIdentity)
	} else {
		err = g.Store(r.Context(), f, storedIdentity)
	}
	if err := errors.Join(err, f.Close()); err != nil {
		r.Fatal(err)
	}
}

// opened gives the last state, to which the sessions that are made of it refer until the test ends.
func (r *reopening) opened() *memory.ConstFile {
	r.Helper()
	data, err := memory.OpenConstFile(r.state)
	if err != nil {
		r.Fatal(err)
	}
	r.Cleanup(func() {
		if err := data.Close(); err != nil {
			r.Error(err)
		}
	})
	return data
}

// unasked reopens the project as it is, and keeps it without having asked anything.
func (r *reopening) unasked() {
	r.Helper()
	data := r.opened()
	made, err := session.Reopen(data.Bytes(), storedIdentity, nil, nil, r.root, analyzer.Configure(analyzer.MaxLevel), all.Plugins()...)
	if err != nil {
		r.Fatal(err)
	}
	r.bare = false
	r.store(made.Session, made.Graph)
}

// runOn has the session that runs take in the changes, unless it is outdated, and compares it with a new one.
func (r *reopening) runOn(what string, paths, want []string) {
	r.Helper()
	outdated, err := r.running.Outdated(paths)
	if err != nil {
		r.Fatal(what, err)
	}
	if outdated {
		return
	}
	r.ranOn++
	var set []plugins.Source
	var gone []string
	for _, path := range paths {
		if hostfs.IsDir(r.root.Host.FS, path) {
			continue
		}
		src, err := os.ReadFile(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			gone = append(gone, path)
		case err != nil:
			r.Fatal(what, err)
		default:
			set = append(set, plugins.Source{Path: path, Src: string(src)})
		}
	}
	if _, err := r.running.Update(set, gone); err != nil {
		r.Fatal(what, err)
	}
	got, err := session.GraphText(r.Context(), r.running.Graph())
	if err != nil {
		r.Fatal(what, err)
	}
	if !slices.Equal(got, want) {
		r.Errorf(errRanOnDiffers, what, only(got, want), only(want, got))
	}
	for path, issues := range r.found(r.running) {
		if !slices.Equal(issues, r.issues[path]) {
			r.Errorf(errRanOnDiffers, what, only(issues, r.issues[path]), only(r.issues[path], issues))
		}
	}
}

// changed reopens the project, compares it with one that is opened, and keeps it as it is then. It gives the line
// of what is analysed again.
func (r *reopening) changed(what string, paths ...string) (again string) {
	r.Helper()
	data := r.opened()
	cfg := analyzer.Configure(analyzer.MaxLevel)
	fresh, err := session.Open(r.root, cfg, all.Plugins()...)
	if err != nil {
		return again
	}
	was, now := r.issues, r.found(fresh)
	r.issues = now
	graph := fresh.Graph()
	want, err := session.GraphText(r.Context(), graph)
	if err != nil {
		r.Fatal(what, err)
	}
	r.runOn(what, paths, want)
	made, err := session.Reopen(data.Bytes(), storedIdentity, paths, nil, r.root, cfg, all.Plugins()...)
	if errors.Is(err, session.ErrOutdated) {
		r.outdated++
		r.store(fresh, graph)
		return again
	}
	r.reopened++
	if err != nil {
		r.Fatalf(errReopening, what, err)
	}
	for path, issues := range now {
		if !slices.Contains(made.Change.Files, path) && !slices.Equal(issues, was[path]) {
			r.Errorf(errIssuesLeft, what, path, only(issues, was[path]), only(was[path], issues))
		}
	}
	for _, path := range made.Change.Files {
		if err := made.Session.Issues(path, func(string, []analyzer.Issue) {}); err != nil {
			r.Fatal(what, err)
		}
	}
	for _, path := range made.Session.Files() {
		checkLines(r.T, made.Session, path)
	}
	got, err := session.GraphText(r.Context(), made.Graph)
	if err != nil {
		r.Fatal(what, err)
	}
	if !slices.Equal(got, want) {
		r.Errorf(errReopenedDiffers, what, only(got, want), only(want, got))
	}
	r.store(made.Session, made.Graph)
	return analysedLine(r.T, what, r.root, made.Change)
}

// copied keeps a copy of a project that is on the disk. The error is that of a project that cannot be opened in another place.
func copied(t *testing.T, of string) (*reopening, *session.Session, error) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), filepath.Base(of))
	if err := os.CopyFS(dir, os.DirFS(of)); err != nil {
		t.Fatal(err)
	}
	r := &reopening{T: t, root: locatedAt(t, dir), dir: t.TempDir()}
	s, err := session.Open(r.root, analyzer.Configure(analyzer.MaxLevel), all.Plugins()...)
	if err != nil {
		return nil, nil, err
	}
	r.issues = r.found(s)
	r.store(s, s.Graph())
	return r, s, nil
}

func reopeningCopy(t *testing.T, of string) *reopening {
	t.Helper()
	r, _, err := copied(t, of)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// step has a text of a file take the place of another one, and reopens the project. It gives the line of what is analysed
// again.
func (r *reopening) step(step []string) string {
	r.Helper()
	path := filepath.Join(r.root.Dir, filepath.FromSlash(step[0]))
	src, err := os.ReadFile(path)
	if err != nil {
		r.Fatal(err)
	}
	if !strings.Contains(string(src), step[1]) {
		r.Fatalf(errNoStep, step[0], step[1])
	}
	r.unasked()
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(src), step[1], step[2])), 0o600); err != nil {
		r.Fatal(err)
	}
	return r.changed(strings.Join(step, separator), path)
}

// TestReopenedProjectsAnalyseWhatRestsOnSteps shows which files are analysed again where code passes templates something else or
// the same, and where names come and go that other files use.
func TestReopenedProjectsAnalyseWhatRestsOnSteps(t *testing.T) {
	for _, c := range []struct{ project, steps, found string }{
		{twigProject, passingSteps, passingFound},
		{routedProject, checkingSteps, checkingFound},
		{magentoProject, supplyingSteps, supplyingFound},
	} {
		t.Run(c.steps, func(t *testing.T) {
			r := reopeningCopy(t, c.project)
			var lines []string
			for _, step := range casefile.Read(t, c.steps) {
				lines = append(lines, r.step(step))
			}
			golden.Check(t, c.found, strings.Join(lines, token.TextNewline))
		})
	}
}

// TestReopenedProjectsTakeInSteps makes changes one after the other, all of which a state can take in, or none: what a constant
// and the code of another file name, and files that a plugin looks into, of which it makes something else or the same.
func TestReopenedProjectsTakeInSteps(t *testing.T) {
	for _, c := range []struct {
		project, steps string
		outdated       bool
	}{
		{routedProject, namingSteps, false},
		{attributedProject, passedSteps, true},
		{attributedProject, emptySteps, false},
		{modelledProject, keptSteps, false},
		{modelledProject, madeSteps, true},
		{consoleProject, consoleKeptSteps, false},
		{consoleProject, consoleMadeSteps, true},
		{twigProject, twigKeptSteps, false},
		{twigProject, twigMadeSteps, true},
		{doctrineProject, doctrineKeptSteps, false},
		{doctrineProject, doctrineMadeSteps, true},
		{wordpressProject, wordpressKeptSteps, false},
		{wordpressProject, wordpressMadeSteps, true},
		{cakePHPProject, cakePHPKeptSteps, false},
		{cakePHPProject, cakePHPMadeSteps, true},
		{codeIgniterProject, codeIgniterKeptSteps, false},
		{codeIgniterProject, codeIgniterMadeSteps, true},
		{yiiProject, yiiKeptSteps, false},
		{yiiProject, yiiMadeSteps, true},
		{drupalProject, drupalKeptSteps, false},
		{drupalProject, drupalMadeSteps, true},
		{magentoProject, magentoKeptSteps, false},
	} {
		t.Run(c.steps, func(t *testing.T) {
			r := reopeningCopy(t, c.project)
			steps := casefile.Read(t, c.steps)
			for _, step := range steps {
				r.step(step)
			}
			if was := len(steps); c.outdated && r.outdated != was || !c.outdated && r.reopened != was {
				t.Errorf(msgReopened, r.reopened, r.outdated)
			}
			if (r.ranOn == 0) != c.outdated {
				t.Errorf(errRanOn, r.ranOn, len(steps))
			}
		})
	}
}

// TestReopenedCallersThatLearnTheSame makes the steps of TestCallersThatLearnTheSame in a project that is reopened for each,
// where no other files are analysed again.
func TestReopenedCallersThatLearnTheSame(t *testing.T) {
	r := reopeningCopy(t, answeringRoot)
	marked := newMarked(answeringRoot)
	var lines []string
	for _, step := range casefile.Read(t, answeringSteps) {
		name := strings.Join(step, separator)
		var paths []string
		for edit := range slices.Chunk(step, fieldsOfEdit) {
			path := filepath.Join(r.root.Dir, edit[0])
			if err := os.WriteFile(path, []byte(marked.put(t, edit).Src), 0o600); err != nil {
				t.Fatal(err)
			}
			paths = append(paths, path)
		}
		lines = append(lines, r.changed(name, paths...))
	}
	golden.Check(t, answeringFound, strings.Join(lines, token.TextNewline))
}

// TestReopenedProjectsTakeInChanges edits, removes and adds files of a project that is on the disk between two runs.
func TestReopenedProjectsTakeInChanges(t *testing.T) {
	inEachProject(t, func(t *testing.T, was project.Root, _ *session.Session) {
		r, s, err := copied(t, was.Dir)
		if err != nil {
			t.Skip(err)
		}
		root, files := r.root, s.Files()
		for at := 0; at < len(files); at += max(1, len(files)/mostReopenedFiles) {
			path := files[at]
			src, err := os.ReadFile(path)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			name := fromRoot(path, root, s)
			write := func(src string) {
				if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if versions := renamed(s, path, string(src)); len(versions) > 0 {
				write(versions[len(versions)-1])
				r.changed(editRenames+name, path)
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			r.changed(editRemoves+name, path, filepath.Dir(path))
			write(string(src))
			r.changed(editAdds+name, path, filepath.Dir(path))
		}
		t.Logf(msgReopened, r.reopened, r.outdated)
	})
}

// TestReopenedProjectsKnowTheirFiles looks whether the code is listed again, which only another file calls for.
func TestReopenedProjectsKnowTheirFiles(t *testing.T) {
	r := reopeningCopy(t, listedProject)
	data, err := os.ReadFile(r.state)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(r.root.Dir, listedDir)
	edited, added := filepath.Join(dir, listedFile), filepath.Join(dir, listedNew)
	if err := os.WriteFile(added, []byte(token.TextOpenTag), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		changed []string
		lists   bool
	}{{nil, false}, {[]string{edited}, false}, {[]string{dir, edited}, true}} {
		root, listed := r.root, false
		root.Host.FS = hostfs.Trace(root.Host.FS, func(path string, by hostfs.Access) { listed = listed || path == dir && by == hostfs.List })
		made, err := session.Reopen(data, storedIdentity, c.changed, nil, root, analyzer.Configure(analyzer.MaxLevel), all.Plugins()...)
		if err != nil {
			t.Fatal(err)
		}
		if listed != c.lists || slices.Contains(made.Session.Files(), added) != c.lists {
			t.Errorf(errListed, c.changed, listed)
		}
	}
}

// TestReopenedProjectsTakeInNames adds to the directory of a project what nothing of it rests on, and removes it, which the kept project takes in.
func TestReopenedProjectsTakeInNames(t *testing.T) {
	r := reopeningCopy(t, namedProject)
	time.Sleep(settle)
	recording := hostfs.Record(r.root.Host.FS)
	root := r.root
	root.Host.FS = recording.FS()
	cfg := analyzer.Configure(analyzer.MaxLevel)
	s, err := session.Open(root, cfg, all.Plugins()...)
	if err != nil {
		t.Fatal(err)
	}
	r.found(s)
	r.store(s, s.Graph())
	scratch := filepath.Join(r.root.Dir, scratchDir)
	for _, c := range []struct {
		name string
		do   func() error
	}{
		{editAdds + scratchDir, func() error { return os.Mkdir(scratch, 0o755) }},
		{editRemoves + scratchDir, func() error { return os.Remove(scratch) }},
	} {
		record := recording.Encode()
		if err := c.do(); err != nil {
			t.Fatal(err)
		}
		since, known := hostfs.Compare(r.root.Host.FS, record)
		if !known || len(since.Changed()) == 0 {
			t.Fatalf(errTakenIn, c.name, since)
		}
		recording = hostfs.Record(r.root.Host.FS)
		recording.GoOn(since)
		root.Host.FS = recording.FS()
		data := r.opened()
		made, err := session.Reopen(data.Bytes(), storedIdentity, since.Changed(), since.Relisted(), root, cfg, all.Plugins()...)
		if err != nil {
			t.Fatalf(errTakenIn, c.name, err)
		}
		r.store(made.Session, made.Graph)
	}
}

// linkedFS is what a project is read from.
type linkedFS interface {
	fs.ReadDirFS
	fs.StatFS
	fs.ReadLinkFS
}

// openedFS tells which files are opened.
type openedFS struct {
	linkedFS
	opened func(path string)
}

func (o openedFS) Open(name string) (fs.File, error) {
	f, err := o.linkedFS.Open(name)
	if err == nil {
		o.opened(hostfs.Abs(name))
	}
	return f, err
}

// settingUp are the files that are read each time, as what there is to look into follows from them.
var settingUp = []string{bundlesFile, autoloadFile}

// TestReopenedProjectsReadWhatChanged looks whether plugins go on with what they found in the files that are as they were.
func TestReopenedProjectsReadWhatChanged(t *testing.T) {
	for of, edited := range map[string]string{attributedProject: symfonyEdited, twigProject: twigEdited} {
		t.Run(filepath.Base(of), func(t *testing.T) {
			r := reopeningCopy(t, of)
			data, err := os.ReadFile(r.state)
			if err != nil {
				t.Fatal(err)
			}
			for _, changed := range [][]string{nil, {filepath.Join(r.root.Dir, filepath.FromSlash(edited))}} {
				root, lock, opened := r.root, sync.Mutex{}, []string{}
				root.Host.FS = openedFS{root.Host.FS.(linkedFS), func(path string) {
					lock.Lock()
					defer lock.Unlock()
					if filepath.Ext(path) == filepath.Ext(edited) && !slices.Contains(settingUp, filepath.Base(path)) {
						opened = append(opened, path)
					}
				}}
				if _, err := session.Reopen(data, storedIdentity, changed, nil, root, analyzer.Configure(analyzer.MaxLevel), all.Plugins()...); err != nil {
					t.Fatal(err)
				}
				slices.Sort(opened)
				if opened = slices.Compact(opened); !slices.Equal(opened, changed) {
					t.Errorf(errOpened, changed, opened)
				}
			}
		})
	}
}
