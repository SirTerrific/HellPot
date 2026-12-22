package config

import (
	"errors"
	"os"
	"strconv"
	"syscall"
)

// openLogAndDrop opens the log file, then, when started as root with PUID set (the Docker image
// sets PUID=65532), switches the process to PUID:PGID. Opening first means that a root owned log
// directory works, whatever else it holds, and that only the log file changes owner.
func openLogAndDrop(file string) (*os.File, error) {
	uid, gid, ok := wantedIDs()
	if !ok || os.Geteuid() != 0 {
		return openLog(file, 0)
	}
	// O_NOFOLLOW: root must not follow a link planted in the log directory
	f, err := openLog(file, syscall.O_NOFOLLOW)
	if err == nil {
		if err = giveFile(f, uid, gid); err != nil {
			_ = f.Close()
		}
	}
	switchUser(uid, gid)
	if err != nil {
		// cap_drop ALL: root cannot write in a directory that only PUID may write to
		return openLog(file, syscall.O_NOFOLLOW)
	}
	return f, nil
}

// giveFile gives the open log file to uid:gid. A file with a second name is refused: it could be a
// hard link to a file that only root may write.
func giveFile(f *os.File, uid, gid int) error {
	info, err := f.Stat()
	if err != nil {
		return err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.Mode().IsRegular() || st.Nlink != 1 {
		return errors.New(f.Name() + " is not a plain file")
	}
	if int(st.Uid) == uid && int(st.Gid) == gid {
		return nil
	}
	if err := f.Chown(uid, gid); err != nil {
		println("WARNING: cannot give " + f.Name() + " to PUID (cap_add CHOWN needed): " + err.Error())
	}
	return nil
}

// dropPrivileges switches a root process to PUID:PGID when no log file is involved.
func dropPrivileges() {
	if uid, gid, ok := wantedIDs(); ok && os.Geteuid() == 0 {
		switchUser(uid, gid)
	}
}

// switchUser keeps the process running as root when it fails (cap_drop ALL without SETUID, SETGID).
func switchUser(uid, gid int) {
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
