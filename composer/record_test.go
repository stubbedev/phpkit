package composer_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stubbedev/phpkit/composer"
	"github.com/stubbedev/phpkit/hostfs"
)

const (
	recordedName    = "SECRET"
	recordedPrefix  = "SEC"
	recordedValue   = "hidden value"
	unsetName       = "UNSET"
	unaskedName     = "UNASKED"
	recordedAsk     = "asked for"
	recordedAbsent  = "asked for and not set"
	recordedElse    = "never asked for"
	errRecordedSame = "%s: unchanged is %t, want %t"
	msgSecretKept   = "the value of a variable is in the record"
)

// TestRecordings changes one variable of the environment after a host was recorded, and looks whether it is seen.
func TestRecordings(t *testing.T) {
	path := filepath.Join(t.TempDir(), composer.ManifestName)
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	host := func(set ...string) composer.Host {
		return composer.Host{FS: hostfs.OS(), Environ: composer.Environ(set), PasswdHome: func() (string, error) { return path, nil }}
	}
	variable := func(name, value string) string { return name + composer.EnvAssign + value }
	secret := variable(recordedName, recordedValue)
	recording := composer.Record(host(secret))
	asked := recording.Host()
	asked.Environ.Lookup(recordedName)
	asked.Environ.Lookup(unsetName)
	asked.Environ.HasPrefix(recordedPrefix)
	if _, err := asked.PasswdHome(); err != nil {
		t.Fatal(err)
	}
	record, err := recording.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(record, []byte(recordedValue)) {
		t.Error(msgSecretKept)
	}
	for _, c := range []struct {
		name string
		now  composer.Host
		same bool
	}{
		{recordedAsk, host(secret), true},
		{recordedAsk, host(variable(recordedName, recordedName)), false},
		{recordedAsk, host(), false},
		{recordedAbsent, host(secret, variable(unsetName, recordedValue)), false},
		{recordedElse, host(secret, variable(unaskedName, recordedValue)), true},
	} {
		if same := composer.Unchanged(c.now, record); same != c.same {
			t.Errorf(errRecordedSame, c.name, same, c.same)
		}
	}
}
