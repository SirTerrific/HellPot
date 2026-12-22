//go:build !linux

package config

import "os"

// Switching users only exists for the Linux Docker image.
func openLogAndDrop(file string) (*os.File, error) { return openLog(file, 0) }

func dropPrivileges() {}
