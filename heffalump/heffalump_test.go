package heffalump

import (
	"bufio"
	"errors"
	"strings"
	"testing"
)

// failAfter accepts limit bytes then fails, like a client hanging up.
type failAfter struct {
	sb    strings.Builder
	limit int
}

func (f *failAfter) Write(p []byte) (int, error) {
	if f.sb.Len()+len(p) > f.limit {
		return 0, errors.New("connection closed")
	}
	return f.sb.Write(p)
}

// Mirrors the router loop: WriteHell must stream markov output and the loop must end once the client is gone.
func TestWriteHellEndsOnClientError(t *testing.T) {
	w := &failAfter{limit: 64 << 10}
	bw := bufio.NewWriter(w)

	var total int64
	for i := 0; ; i++ {
		if i > 1000 {
			t.Fatal("WriteHell never reported the writer error")
		}
		n, err := DefaultHeffalump.WriteHell(bw)
		total += n
		if err != nil {
			break
		}
	}

	if total == 0 || !strings.HasPrefix(w.sb.String(), "<html>\n<body>\n") {
		t.Fatalf("unexpected output: total=%d prefix=%q", total, w.sb.String()[:min(20, w.sb.Len())])
	}
}

// One WriteHell call must stream until the client is gone, with a single HTML header: a fresh
// header every few KB makes the output repetitive and wastes work.
func TestWriteHellSingleStream(t *testing.T) {
	w := &failAfter{limit: 256 << 10}
	bw := bufio.NewWriter(w)

	if _, err := DefaultHeffalump.WriteHell(bw); err == nil {
		t.Fatal("WriteHell must return the writer error")
	}
	if c := strings.Count(w.sb.String(), "<html>"); c != 1 {
		t.Fatalf("html headers = %d, want 1", c)
	}
}

// The chain must keep going across reads instead of starting the document over every 4 KB.
func TestStreamDoesNotRestartOnEveryRead(t *testing.T) {
	w := &failAfter{limit: 1 << 20}
	_, _ = DefaultHeffalump.WriteHell(bufio.NewWriter(w))
	if c := strings.Count(w.sb.String(), "<!DOCTYPE"); c > 20 {
		t.Fatalf("document restarted %d times in 1 MiB", c)
	}
}

// Reading in tiny pieces must give whole words: a word cut at the end of p continues in the next read.
func TestStreamKeepsSplitWords(t *testing.T) {
	mm := MarkovMap{}
	mm.Add("", "", "alpha")
	mm.Add("", "alpha", "beta")
	mm.Add("alpha", "beta", "alpha")
	mm.Add("beta", "alpha", "beta")
	r := mm.Reader()
	var got strings.Builder
	p := make([]byte, 3)
	for got.Len() < 22 {
		n, _ := r.Read(p)
		got.Write(p[:n])
	}
	if want := "alpha\nbeta\nalpha\nbeta\n"; !strings.HasPrefix(got.String(), want) {
		t.Fatalf("got %q, want prefix %q", got.String(), want)
	}
}
