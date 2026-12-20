package composer

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/internal/casefile"
)

const (
	schemaDocumentCases = "schema/documents.txt"
	schemaEmailCases    = "schema/email.txt"
	schemaURICases      = "schema/uri.txt"
	schemaStackCases    = "schema/pcre_stack.txt"

	verdictPass   = "pass"
	verdictFail   = "fail"
	verdictSyntax = "syntax"

	errVerdict      = "case %d: unknown verdict %q"
	errWantPass     = "case %d %q: Composer accepts it, got %v"
	errWantFail     = "case %d %q: Composer rejects it, got nil"
	errWantSentinel = "case %d %q: error %v does not wrap ErrSchema"
	errFormat       = "case %d %q: valid = %t, Composer says %s"
	errCount        = "case %d: count %q: %v"
	errStack        = "case %d %s of %d bytes: %v, Composer says %s"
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

func TestSchemaPCREStack(t *testing.T) {
	for i, c := range casefile.Fixed(t, schemaStackCases, 9) {
		var b strings.Builder
		b.WriteString(c[2])
		for _, part := range [][3]string{{c[3], c[4], c[5]}, {c[6], c[7], c[8]}} {
			n, err := strconv.Atoi(part[1])
			if err != nil {
				t.Fatalf(errCount, i, part[1], err)
			}
			b.WriteString(strings.Repeat(part[0], n))
			b.WriteString(part[2])
		}
		doc, err := json.Marshal(map[string]string{c[1]: b.String()})
		if err != nil {
			t.Fatal(err)
		}
		if err := checkSchema(doc); (err == nil) != wantValid(t, i, c[0]) {
			t.Errorf(errStack, i, c[1], b.Len(), err, c[0])
		}
	}
}
