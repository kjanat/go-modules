package witcli

import (
	"io"

	"github.com/kjanat/go-modules/wit/logging"
)

// Logger writes log messages at the level selected by the CLI flags.
func Logger(out io.Writer, verbose, debug bool) logging.Logger {
	level := logging.LevelWarn
	if debug {
		level = logging.LevelDebug
	} else if verbose {
		level = logging.LevelInfo
	}
	return logging.NewLogger(out, level)
}
