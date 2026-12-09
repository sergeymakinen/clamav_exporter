package exporter

import (
	"bufio"
	"bytes"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"testing"
	"time"
)

// fakeClamd answers like clamd in IDSESSION mode: z-commands are NUL-terminated,
// replies are "<id>: <reply>\0", END closes the connection.
func fakeClamd(t *testing.T) (*url.URL, func()) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				r := bufio.NewReader(c)
				id := 0
				for {
					cmd, err := r.ReadBytes(0)
					if err != nil {
						return
					}
					cmd = bytes.TrimSuffix(bytes.TrimPrefix(cmd, []byte("z")), []byte{0})
					var reply string
					switch string(cmd) {
					case "IDSESSION":
						continue
					case "PING":
						reply = "PONG"
					case "VERSION":
						reply = "ClamAV 1.5.1/27845/Tue Dec  9 08:00:00 2026"
					case "STATS":
						reply = "POOLS: 1\n\nSTATE: VALID PRIMARY\nTHREADS: live 1  idle 0 max 10 idle-timeout 30\nQUEUE: 0 items\n\tSTATS 0.000033 \n\nMEMSTATS: heap N/A mmap N/A used N/A free N/A releasable N/A pools 1 pools_used 1306.837M pools_total 1306.882M\nEND"
					case "END":
						return
					}
					id++
					fmt.Fprintf(c, "%d: %s\000", id, reply)
				}
			}(c)
		}
	}()
	return &url.URL{Scheme: "tcp", Host: ln.Addr().String()}, func() { ln.Close() }
}

// TestScrapeSocket_NoTimeouts scrapes a fake clamd many times: with the commands written by a
// separate goroutine, a few scrapes waited out the whole timeout (issue #50).
func TestScrapeSocket_NoTimeouts(t *testing.T) {
	addr, stop := fakeClamd(t)
	defer stop()
	var logs bytes.Buffer
	e, err := New(addr, 300*time.Millisecond, 0, slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	const n = 2000
	failed := 0
	for i := 0; i < n; i++ {
		if _, ok := e.scrapeSocket(); !ok {
			failed++
		}
	}
	if failed > 0 {
		t.Errorf("%d of %d scrapes failed; first log line: %s", failed, n, bytes.SplitN(logs.Bytes(), []byte("\n"), 2)[0])
	}
}
