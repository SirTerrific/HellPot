package http

import (
	"bufio"
	"bytes"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fasthttp/router"
	"github.com/rs/zerolog"
	"github.com/valyala/fasthttp/fasthttputil"

	"github.com/SirTerrific/HellPot/internal/config"
)

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// The NEW and FINISH lines are read by external tools: keys, order and values must not change.
// One real request also checks the trap is announced as HTML.
func TestRequestLogLines(t *testing.T) {
	var out syncBuffer
	logger := zerolog.New(&out).Level(zerolog.InfoLevel).With().Timestamp().Logger()
	config.UseragentBlacklistMatchers, config.Trace, config.HeaderName = nil, false, "X-Real-IP"

	r := router.New()
	r.GET("/{path:*}", hellPot)
	srv := getSrv(r)
	log, srv.Logger = &logger, &logger
	ln := fasthttputil.NewInmemoryListener()
	go func() { _ = srv.Serve(ln) }()

	conn, err := ln.Dial()
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(conn, "GET /wp-login.php HTTP/1.1\r\nHost: x\r\nUser-Agent: bot\r\nX-Real-IP: 1.2.3.4\r\n\r\n")
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := resp.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if _, err = io.ReadFull(resp.Body, make([]byte, 64<<10)); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()

	for i := 0; i < 500 && !strings.Contains(out.String(), "FINISH"); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	got := regexp.MustCompile(`"(BYTES|DURATION)":[0-9.]+`).ReplaceAllString(out.String(), `"$1":N`)
	got = regexp.MustCompile(`"time":"[^"]+"`).ReplaceAllString(got, `"time":T`)
	const fields = `{"level":"info","USERAGENT":"bot","REMOTE_ADDR":"1.2.3.4","URL":"/wp-login.php",`
	want := fields + `"time":T,"message":"NEW"}` + "\n" + fields + `"BYTES":N,"DURATION":N,"time":T,"message":"FINISH"}` + "\n"
	if got != want {
		t.Fatalf("log lines:\n%s\nwant:\n%s", got, want)
	}
}
