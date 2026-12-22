package config

import (
	"errors"
	"flag"
	"io"
	"os"
)

var (
	forceDebug = false
	forceTrace = false
)

// argParse accepts -x, --x and --config=file. Anything unknown stops HellPot: ignoring it would
// silently run with another configuration than the one asked for.
func argParse() {
	fs := flag.NewFlagSet(Title, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	for name, v := range map[string]*bool{
		"v": &forceDebug, "debug": &forceDebug, "vv": &forceTrace, "trace": &forceTrace,
		"nocolor": &noColorForce, "banner": &BannerOnly, "genconfig": &GenConfig,
	} {
		fs.BoolFunc(name, "", func(s string) error {
			if s != "true" { // --debug=false would be accepted and change nothing
				return errors.New("this option takes no value")
			}
			*v = true
			return nil
		})
	}
	load := func(path string) error {
		loadCustomConfig(path)
		return nil
	}
	fs.Func("c", "", load)
	fs.Func("config", "", load)

	err := fs.Parse(os.Args[1:])
	switch {
	case errors.Is(err, flag.ErrHelp):
		printUsage()
	case err == nil && fs.NArg() > 0:
		err = errors.New("unexpected argument: " + fs.Arg(0))
	}
	if err != nil {
		println(err.Error() + " (see --help)")
		os.Exit(1)
	}
}
