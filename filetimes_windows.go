// SPDX-License-Identifier: AGPL-3.0-only

//go:build windows

package main

import (
	"os"
	"syscall"
	"time"
)

func fileTimeEntries(info os.FileInfo) []entry {
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok {
		return []entry{{"Modified", timeText(info.ModTime())}}
	}
	return []entry{
		{"Created", timeText(time.Unix(0, data.CreationTime.Nanoseconds()))},
		{"Modified", timeText(time.Unix(0, data.LastWriteTime.Nanoseconds()))},
		{"Last accessed", timeText(time.Unix(0, data.LastAccessTime.Nanoseconds()))},
	}
}
