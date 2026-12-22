package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// dropPrivileges runs only when started as root with PUID set (the Docker image sets PUID=65532).
// It gives HellPot's log files to PUID:PGID, then switches the process to that user,
// so a host directory mounted on /logs and owned by root still receives the log file.
// Any failure (e.g. cap_drop ALL without CHOWN, SETUID, SETGID) keeps the process running as root.
func dropPrivileges(dir string) {
	uid, gid, ok := wantedIDs()
	if !ok || os.Geteuid() != 0 {
		return
	}
	if dir != "" {
		giveLogDir(dir, uid, gid)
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

// giveLogDir gives the HellPot* files of dir to uid:gid. The directory itself is given away only when
// it holds nothing else: it may be a shared host folder such as /var/log.
func giveLogDir(dir string, uid, gid int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		println("WARNING: cannot read " + dir + ": " + err.Error())
		return
	}
	var ours []string
	shared := false
	for _, e := range entries {
		if e.Type().IsRegular() && strings.HasPrefix(e.Name(), Title) {
			ours = append(ours, filepath.Join(dir, e.Name()))
			continue
		}
		shared = true
	}
	if !shared {
		ours = append(ours, dir)
	}
	for _, p := range ours {
		if owns(p, uid, gid) {
			continue
		}
		if err := os.Lchown(p, uid, gid); err != nil {
			println("WARNING: cannot give " + p + " to PUID (cap_add CHOWN needed): " + err.Error())
		}
	}
	if shared && !owns(dir, uid, gid) {
		println("WARNING: " + dir + " holds files that are not HellPot logs, its owner is left unchanged. Use a dedicated log directory, or give it to PUID yourself.")
	}
}

func owns(p string, uid, gid int) bool {
	var st syscall.Stat_t
	return syscall.Lstat(p, &st) == nil && int(st.Uid) == uid && int(st.Gid) == gid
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
