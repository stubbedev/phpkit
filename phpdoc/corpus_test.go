package phpdoc_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/internal/phpref"
	"github.com/stubbedev/phpkit/internal/treetest"
	"github.com/stubbedev/phpkit/parser"
	"github.com/stubbedev/phpkit/phpdoc"
	"github.com/stubbedev/phpkit/token"
)

const (
	errorContext         = 20
	carriageReturn       = string(rune(token.CharCarriageReturn))
	quotedCRLF           = `\r\n`
	quotedNewline        = `\n`
	quotedCarriageReturn = `\r`
	readingProse         = "%q %q\n"
	readingTag           = "%s %q\n"
	readingError         = "%s\n"
	logDocError          = "%s: %s in %q"
	logDocTotals         = "%d docs, %d tags, %d errors"
	logDocs              = "%d docs"
	errTagOutside        = "%s: tag %v outside %v"
	errReprinted         = "%s: %q prints as %q, which prints as %q"
	errLineBreaks        = "%s: with %q line breaks\n%s\nreads as\n%s"
)

func TestCorpusDocsReparseAsPrinted(t *testing.T) {
	var d phpdoc.Doc
	docs, tags, failed := 0, 0, 0
	for path, src := range phpref.ReadAll(t, phpref.Corpus(t)) {
		tree, err := parser.Parse(src, token.Latest)
		tree = treetest.Keep(t, tree, err)
		for doc := range tree.Docs() {
			d.Parse(src, doc.Doc)
			docs++
			tags += len(d.Tags)
			failed += len(d.Errors)
			for _, e := range d.Errors {
				if testing.Verbose() {
					t.Logf(logDocError, path, e.Message, src[e.Start:min(e.End+errorContext, doc.Doc.End)])
				}
			}
			for _, tag := range d.Tags {
				if tag.Span.Start < doc.Doc.Start || tag.Span.End > doc.Doc.End {
					t.Errorf(errTagOutside, path, tag.Span, doc.Doc)
				}
				for _, typ := range []phpdoc.Type{tag.Type, tag.Bound, tag.Lower, tag.Default, tag.From} {
					if typ.IsNil() || tag.Kind == phpdoc.TagMethod || tag.Flags&phpdoc.TagMatchesGlobals != 0 {
						continue
					}
					printed := typ.String()
					if again := returnType(t, printed).String(); again != printed {
						t.Errorf(errReprinted, path, typ.Text(), printed, again)
					}
				}
			}
		}
	}
	t.Logf(logDocTotals, docs, tags, failed)
}

type comment struct {
	src  string
	span ast.Span
}

func corpusComments(b *testing.B) [][]comment {
	var files [][]comment
	size := 0
	for _, src := range phpref.ReadAll(b, phpref.Corpus(b)) {
		tree, err := parser.Parse(src, token.Latest)
		tree = treetest.Keep(b, tree, err)
		var comments []comment
		for doc := range tree.Docs() {
			comments = append(comments, comment{src, doc.Doc})
			size += int(doc.Doc.End - doc.Doc.Start)
		}
		files = append(files, comments)
	}
	b.SetBytes(int64(size))
	b.ReportAllocs()
	return files
}

func BenchmarkParse(b *testing.B) {
	all := slices.Concat(corpusComments(b)...)
	var d phpdoc.Doc
	for b.Loop() {
		for _, c := range all {
			d.Parse(c.src, c.span)
		}
	}
}

func BenchmarkParseWithDocPerFile(b *testing.B) {
	files := corpusComments(b)
	for b.Loop() {
		for _, comments := range files {
			phpdoc.Inspect(func(d *phpdoc.Doc) {
				for _, c := range comments {
					d.Parse(c.src, c.span)
				}
			})
		}
	}
}

var quotedLineBreaks = strings.NewReplacer(quotedCRLF, quotedNewline, quotedCarriageReturn, quotedNewline)

func reading(d *phpdoc.Doc, src string) string {
	var b strings.Builder
	fmt.Fprintf(&b, readingProse, d.Prose(d.Summary), d.Prose(d.Description))
	for i := range d.Tags {
		fmt.Fprintf(&b, readingTag, quotedLineBreaks.Replace(describe(d, src, &d.Tags[i])), d.Prose(d.Tags[i].Description))
	}
	for _, e := range d.Errors {
		fmt.Fprintf(&b, readingError, e.Message)
	}
	return b.String()
}

func TestCorpusDocsReadTheSameWithEveryLineBreak(t *testing.T) {
	var d phpdoc.Doc
	docs := 0
	for path, src := range phpref.ReadAll(t, phpref.Corpus(t)) {
		tree, err := parser.Parse(src, token.Latest)
		tree = treetest.Keep(t, tree, err)
		for doc := range tree.Docs() {
			lf := strings.ReplaceAll(doc.Doc.Text(src), token.TextCRLF, token.TextNewline)
			d.Parse(lf, ast.Span{End: uint32(len(lf))})
			want := reading(&d, lf)
			for _, brk := range []string{token.TextCRLF, carriageReturn} {
				variant := strings.ReplaceAll(lf, token.TextNewline, brk)
				d.Parse(variant, ast.Span{End: uint32(len(variant))})
				if got := reading(&d, variant); got != want {
					t.Errorf(errLineBreaks, path, brk, got, want)
				}
			}
			docs++
		}
	}
	t.Logf(logDocs, docs)
}
