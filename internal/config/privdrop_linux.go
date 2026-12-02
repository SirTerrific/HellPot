package config

import (
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

// dropPrivileges runs only when started as root with PUID set (the Docker image sets PUID=65532).
// It gives the log directory and its files to PUID:PGID, then switches the process to that user,
// so a host directory mounted on /logs and owned by root still receives the log file.
// Any failure (e.g. cap_drop ALL without CHOWN, SETUID, SETGID) keeps the process running as root.
func dropPrivileges(dir string) {
	uid, gid, ok := wantedIDs()
	if !ok || os.Geteuid() != 0 {
		return
	}
	if dir != "" {
		entries, _ := os.ReadDir(dir)
		paths := []string{dir}
		for _, e := range entries {
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
		for _, p := range paths {
			var st syscall.Stat_t
			if syscall.Lstat(p, &st) == nil && int(st.Uid) == uid && int(st.Gid) == gid {
				continue
			}
			if err := os.Lchown(p, uid, gid); err != nil {
				println("WARNING: cannot give " + p + " to PUID (cap_add CHOWN needed): " + err.Error())
			}
		}
	}
	err := syscall.Setgroups(nil)
	if err == nil {
		err = syscall.Setgid(gid)
	}
	if err == nil {
		err = syscall.Setuid(uid)
	}
	if err != nil {
		println("WARNING: cannot switch to PUID, still running as root (cap_add SETUID and SETGID needed): " + err.Error())
	}
}

// wantedIDs reads PUID and PGID; PGID defaults to PUID. Invalid or root values are ignored.
func wantedIDs() (uid, gid int, ok bool) {
	uid, err := strconv.Atoi(os.Getenv("PUID"))
	if err != nil || uid <= 0 {
		return 0, 0, false
	}
	gid = uid
	if s := os.Getenv("PGID"); s != "" {
		if gid, err = strconv.Atoi(s); err != nil || gid <= 0 {
			return 0, 0, false
		}
	}
	return uid, gid, true
}
