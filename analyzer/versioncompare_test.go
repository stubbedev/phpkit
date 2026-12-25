package analyzer_test

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/phpkit/analyzer"
)

const (
	comparedVersions = "testdata/versioncompare.tsv"
	columnSeparator  = "\t"
	msgCompared      = "%q against %q gives %d, PHP says %s"
)

func TestVersionsCompareLikePHP(t *testing.T) {
	f, err := os.Open(comparedVersions)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		row := strings.Split(lines.Text(), columnSeparator)
		if order := analyzer.CompareVersions(row[0], row[1]); strconv.Itoa(order) != row[2] {
			t.Errorf(msgCompared, row[0], row[1], order, row[2])
		}
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
}
