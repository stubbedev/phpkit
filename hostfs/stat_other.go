//go:build !linux || !(amd64 || arm64)

package hostfs

import "os"

func hostStat(abs string) (fileInfo, error) { return infoOf(os.Stat(abs)) }

func hostLstat(abs string) (fileInfo, error) { return infoOf(os.Lstat(abs)) }
