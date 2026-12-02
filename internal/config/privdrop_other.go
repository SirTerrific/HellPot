//go:build !linux

package config

// dropPrivileges only exists for the Linux Docker image.
func dropPrivileges(string) {}
