package config

import (
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

var (
	// CurrentLogFile is used for accessing the location of the currently used log file across packages.
	CurrentLogFile string
	logFile        io.Writer
	logDir         string
	logger         zerolog.Logger
)

func prepLogDir() {
	logDir = snek.String("logger.directory")
	if logDir == "" {
		logDir = filepath.Join(home, ".local", "share", Title, "logs")
	}
	_ = os.MkdirAll(logDir, 0750)
}

// StartLogger instantiates an instance of our zerolog loggger so we can hook it in our main package.
// While this does return a logger, it should not be used for additional retrievals of the logger. Use GetLogger().
func StartLogger(pretty bool, targets ...io.Writer) zerolog.Logger {
	logFileName := "HellPot"

	if snek.Bool("logger.use_date_filename") {
		tn := strings.ReplaceAll(time.Now().Format(time.RFC822), " ", "_")
		tn = strings.ReplaceAll(tn, ":", "-")
		logFileName = logFileName + "_" + tn
	}

	var err error

	switch {
	case len(targets) > 0:
		dropPrivileges()
		logFile = io.MultiWriter(targets...)
	default:
		prepLogDir()
		CurrentLogFile = path.Join(logDir, logFileName+".log")
		logFile, err = openLogAndDrop(CurrentLogFile)
		if err != nil {
			// e.g. a read-only or root owned log directory: keep the honeypot running, console only
			println("WARNING: cannot create log file, logging to console only: " + err.Error())
			CurrentLogFile = "(console only)"
			logFile = io.Discard
		}
	}

	var logWriter = logFile

	if pretty {
		logWriter = zerolog.MultiLevelWriter(zerolog.ConsoleWriter{TimeFormat: ConsoleTimeFormat, NoColor: NoColor, Out: os.Stdout}, logFile)
	}

	logger = zerolog.New(logWriter).With().Timestamp().Logger()
	return logger
}

// openLog appends to file, creating it when missing.
func openLog(file string, flags int) (*os.File, error) {
	// #nosec G304 G302 -- the path comes from the configuration, never from a client
	return os.OpenFile(file, os.O_RDWR|os.O_CREATE|os.O_APPEND|flags, 0o666)
}

// GetLogger retrieves our global logger object.
func GetLogger() *zerolog.Logger {
	// future logic here
	return &logger
}
