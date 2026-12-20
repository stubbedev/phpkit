package composer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	settingEnvPrefix      = "COMPOSER_"
	settingDirSuffix      = "-dir"
	settingTrimmed        = token.TextPathSeparator + token.TextNamespaceSeparator
	settingRefPattern     = `\{\$(.+)\}`
	phpNumericPattern     = `^[ \t\n\r\v\f]*([+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?)`
	phpTrue               = "1"
	cacheSubdir           = "cache"
	keyHome               = "home"
	keyVendorDir          = "vendor-dir"
	keyBinDir             = "bin-dir"
	keyDataDir            = "data-dir"
	keyCacheDir           = "cache-dir"
	keyCacheFilesDir      = "cache-files-dir"
	keyCacheRepoDir       = "cache-repo-dir"
	keyCacheVcsDir        = "cache-vcs-dir"
	keyCafile             = "cafile"
	keyCapath             = "capath"
	keyProcessTimeout     = "process-timeout"
	keyCacheReadOnly      = "cache-read-only"
	keyHtaccessProtect    = "htaccess-protect"
	keyDisableTLS         = "disable-tls"
	keySecureHTTP         = "secure-http"
	keyUseGithubAPI       = "use-github-api"
	keyLock               = "lock"
	keySourceFallback     = "source-fallback"
	keyCacheTTL           = "cache-ttl"
	keyCacheFilesMaxsize  = "cache-files-maxsize"
	keyCacheFilesTTL      = "cache-files-ttl"
	keyBinCompat          = "bin-compat"
	keyDiscardChanges     = "discard-changes"
	keyGithubProtocols    = "github-protocols"
	keyAudit              = "audit"
	keyPolicy             = "policy"
	defaultBinDir         = "{$" + keyVendorDir + "}/bin"
	defaultCacheFilesDir  = "{$" + keyCacheDir + "}/files"
	defaultCacheRepoDir   = "{$" + keyCacheDir + "}/repo"
	defaultCacheVcsDir    = "{$" + keyCacheDir + "}/vcs"
	defaultProcessTimeout = "300"
)

var (
	settingRef = regexp.MustCompile(settingRefPattern)
	phpNumeric = regexp.MustCompile(phpNumericPattern)
)

type settingDefault func(*locator) (string, error)

func fixedDefault(v string) settingDefault {
	return func(*locator) (string, error) { return v, nil }
}

var envSettings = map[string]settingDefault{
	keyVendorDir:      fixedDefault(defaultVendorDir),
	keyBinDir:         fixedDefault(defaultBinDir),
	keyDataDir:        (*locator).defaultDataDir,
	keyCacheDir:       (*locator).defaultCacheDir,
	keyCacheFilesDir:  fixedDefault(defaultCacheFilesDir),
	keyCacheRepoDir:   fixedDefault(defaultCacheRepoDir),
	keyCacheVcsDir:    fixedDefault(defaultCacheVcsDir),
	keyCafile:         fixedDefault(token.TextNone),
	keyCapath:         fixedDefault(token.TextNone),
	keyProcessTimeout: fixedDefault(defaultProcessTimeout),
}

var unevaluatedSettings = []string{
	keyCacheReadOnly, keyHtaccessProtect, keyDisableTLS, keySecureHTTP, keyUseGithubAPI, keyLock, keySourceFallback,
	keyCacheTTL, keyCacheFilesMaxsize, keyCacheFilesTTL, keyBinCompat, keyDiscardChanges, keyGithubProtocols, keyAudit, keyPolicy,
}

func (l *locator) setting(key string) (string, error) {
	if slices.Contains(l.evaluating, key) {
		return token.TextNone, fmt.Errorf(errSettingCycle, key, ErrSetting)
	}
	l.evaluating = append(l.evaluating, key)
	defer func() { l.evaluating = l.evaluating[:len(l.evaluating)-1] }()
	if fallback, ok := envSettings[key]; ok {
		return l.envSetting(key, fallback)
	}
	if key == keyHome {
		return l.homeSetting()
	}
	if slices.Contains(unevaluatedSettings, key) {
		return token.TextNone, fmt.Errorf(errSettingUnevaluated, key, ErrSetting)
	}
	v, ok, err := l.configured(key)
	if err != nil {
		return token.TextNone, err
	}
	if !ok {
		return token.TextNone, fmt.Errorf(errSettingUnset, key, ErrSetting)
	}
	return l.process(v)
}

func settingEnv(key string) string {
	return settingEnvPrefix + strings.ToUpper(strings.ReplaceAll(key, string(rune(token.CharMinus)), string(rune(token.CharUnderscore))))
}

func (l *locator) rawEnvSetting(key string, fallback settingDefault) (string, error) {
	if v, ok := l.env.get(settingEnv(key)); ok {
		return v, nil
	}
	v, ok, err := l.configured(key)
	if err != nil || ok {
		return v, err
	}
	return fallback(l)
}

func (l *locator) envSetting(key string, fallback settingDefault) (string, error) {
	v, err := l.rawEnvSetting(key, fallback)
	if err != nil {
		return token.TextNone, err
	}
	if key == keyProcessTimeout {
		return phpTimeout(v), nil
	}
	if v, err = l.process(v); err != nil {
		return token.TextNone, err
	}
	v = l.expandPath(strings.TrimRight(v, settingTrimmed))
	if strings.HasSuffix(key, settingDirSuffix) {
		return resolve(l.dir, v), nil
	}
	return v, nil
}

func phpTimeout(v string) string {
	m := phpNumeric.FindStringSubmatch(v)
	if m == nil {
		return strconv.Itoa(0)
	}
	f, _ := strconv.ParseFloat(m[1], 64)
	switch {
	case f <= 0:
		return strconv.Itoa(0)
	case f >= math.MaxInt64:
		return strconv.FormatInt(math.MaxInt64, 10)
	}
	return strconv.FormatInt(int64(f), 10)
}

func (l *locator) homeSetting() (string, error) {
	v, ok, err := l.configured(keyHome)
	if err != nil {
		return token.TextNone, err
	}
	if !ok {
		return l.foundHome(keyHome)
	}
	v, err = l.process(l.expandPath(v))
	return strings.TrimRight(v, settingTrimmed), err
}

func (l *locator) foundHome(key string) (string, error) {
	home, ok := l.home()
	if !ok {
		return token.TextNone, fmt.Errorf(errSettingNoHome, key, ErrSetting)
	}
	return home, nil
}

func (l *locator) defaultDataDir() (string, error) {
	home, err := l.foundHome(keyDataDir)
	if err != nil {
		return token.TextNone, err
	}
	if _, ok := l.env.truthy(homeEnv); ok {
		return home, nil
	}
	return l.platformDataDir(home), nil
}

func (l *locator) defaultCacheDir() (string, error) {
	home, err := l.foundHome(keyCacheDir)
	if err != nil {
		return token.TextNone, err
	}
	if _, ok := l.env.truthy(homeEnv); ok {
		return filepath.Join(home, cacheSubdir), nil
	}
	return l.platformCacheDir(home), nil
}

func (l *locator) process(v string) (string, error) {
	refs := settingRef.FindAllStringSubmatchIndex(v, -1)
	if refs == nil {
		return v, nil
	}
	var b strings.Builder
	last := 0
	for _, ref := range refs {
		value, err := l.setting(v[ref[2]:ref[3]])
		if err != nil {
			return token.TextNone, err
		}
		b.WriteString(v[last:ref[0]])
		b.WriteString(value)
		last = ref[1]
	}
	b.WriteString(v[last:])
	return b.String(), nil
}

func (l *locator) configured(key string) (string, bool, error) {
	if raw, ok := l.manifest.Config[key]; ok {
		return phpString(key, raw)
	}
	global, err := l.globalConfig()
	if err != nil {
		return token.TextNone, false, err
	}
	if raw, ok := global[key]; ok {
		return phpString(key, raw)
	}
	return token.TextNone, false, nil
}

func (l *locator) globalConfig() (map[string]json.RawMessage, error) {
	if l.globalRead {
		return l.globalSettings, nil
	}
	l.globalRead = true
	home, ok := l.home()
	if !ok {
		return nil, nil
	}
	l.global = filepath.Join(home, globalConfigFile)
	g, err := readManifest(l.host.FS, l.global)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	l.globalSettings = g.Config
	return l.globalSettings, nil
}

func phpString(key string, raw json.RawMessage) (string, bool, error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return token.TextNone, false, fmt.Errorf(errSettingValue, key, raw, err)
	}
	switch v := v.(type) {
	case string:
		return v, true, nil
	case bool:
		if v {
			return phpTrue, true, nil
		}
		return token.TextNone, true, nil
	case nil:
		return token.TextNone, true, nil
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return strconv.FormatInt(n, 10), true, nil
		}
	}
	return token.TextNone, false, fmt.Errorf(errSettingValue, key, raw, ErrSetting)
}
