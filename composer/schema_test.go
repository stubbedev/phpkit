package composer

import (
	"errors"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	schemaDocumentCases = "schema/documents.txt"
	schemaEmailCases    = "schema/email.txt"
	schemaURICases      = "schema/uri.txt"

	verdictPass   = "pass"
	verdictFail   = "fail"
	verdictSyntax = "syntax"

	errVerdict      = "case %d: unknown verdict %q"
	errWantPass     = "case %d %q: Composer accepts it, got %v"
	errWantFail     = "case %d %q: Composer rejects it, got nil"
	errWantSentinel = "case %d %q: error %v does not wrap ErrSchema"
	errFormat       = "case %d %q: valid = %t, Composer says %s"
)

func wantValid(t *testing.T, i int, verdict string) bool {
	t.Helper()
	switch verdict {
	case verdictPass:
		return true
	case verdictFail, verdictSyntax:
		return false
	}
	t.Fatalf(errVerdict, i, verdict)
	return false
}

func TestSchemaDocuments(t *testing.T) {
	for i, c := range casefile.Fixed(t, schemaDocumentCases, 2) {
		err := checkSchema([]byte(c[1]))
		switch {
		case wantValid(t, i, c[0]) && err != nil:
			t.Errorf(errWantPass, i, c[1], err)
		case !wantValid(t, i, c[0]) && err == nil:
			t.Errorf(errWantFail, i, c[1])
		case err != nil && !errors.Is(err, ErrSchema):
			t.Errorf(errWantSentinel, i, c[1], err)
		}
	}
}

func TestSchemaFormats(t *testing.T) {
	for _, f := range []struct {
		cases string
		valid func(string) bool
	}{
		{schemaEmailCases, validEmail},
		{schemaURICases, validURI},
	} {
		for i, c := range casefile.Fixed(t, f.cases, 2) {
			if got := f.valid(c[1]); got != wantValid(t, i, c[0]) {
				t.Errorf(errFormat, i, c[1], got, c[0])
			}
		}
	}
}
