/*
Package heffalump attempts to encapsulate the original work by carlmjohnson on heffalump
https://github.com/carlmjohnson/heffalump
*/
package heffalump

import (
	"bufio"
	"fmt"
	"io"

	"github.com/SirTerrific/HellPot/internal/config"
)

var log = config.GetLogger()

// DefaultHeffalump represents a Heffalump type
var DefaultHeffalump *Heffalump

// Heffalump represents our markov map from Heffalump
type Heffalump struct {
	mm MarkovMap
}

// NewHeffalump instantiates a new Heffalump for markov generation and io operations.
func NewHeffalump(mm MarkovMap) *Heffalump {
	return &Heffalump{mm: mm}
}

// WriteHell writes markov chain heffalump hell to the provided io.Writer
func (h *Heffalump) WriteHell(bw *bufio.Writer) (n int64, err error) {

	defer func() {
		if r := recover(); r != nil {
			log.Error().Interface("caller", r).Msg("panic recovered!")
			err = fmt.Errorf("panic: %v", r)
		}
	}()

	if _, err = bw.WriteString("<html>\n<body>\n"); err != nil {
		return n, err
	}
	// the stream never ends, so io.Copy only returns when the client is gone
	return io.Copy(bw, h.mm.Reader())
}
