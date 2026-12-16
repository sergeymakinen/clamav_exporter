package exporter

import (
	"bufio"
	"bytes"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/promslog"
)

func TestExporter_scrapeClamd(t *testing.T) {
	files, err := filepath.Glob("testdata/*-socket.txt")
	if err != nil {
		t.Fatal(err)
	}

	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			address := fakeClamd{replies: loadSocketReplies(t, file)}.start(t)
			exporter, err := New(address, time.Second, 0, promslog.NewNopLogger())
			if err != nil {
				t.Fatalf("New() = _, %v; want nil", err)
			}

			outFile := strings.Replace(file, "-socket.txt", "-metrics.txt", 1)
			if _, err := os.Stat(outFile); err == nil {
				out, err := os.ReadFile(outFile)
				if err != nil {
					t.Fatal(err)
				}

				if err = testutil.CollectAndCompare(exporter, bytes.NewReader(out)); err != nil {
					t.Errorf("testutil.CollectAndCompare() = %v; want nil", err)
				}
			} else {
				if err = os.WriteFile(outFile, collect(t, exporter), 0666); err != nil {
					t.Fatal(err)
				}

				t.Logf("wrote %s golden master", outFile)
			}
		})
	}
}

func TestExporter_Collect_Clamd(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping TestExporter_Collect_Clamd during short test")
	}
	cmd := exec.Command("docker", "compose", "-f", "../testdata/docker/compose.yml", "exec", "clamav", "clamdscan", "-V")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(strings.TrimSpace(string(out)), "/")
	if len(parts) < 3 {
		t.Fatalf("failed to parse clamdscan -V output:\n%s", out)
	}
	ver, err := strconv.Atoi(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	tm, err := time.Parse("Mon Jan 2 15:04:05 2006", parts[2])
	if err != nil {
		t.Fatal(err)
	}
	address, _ := url.Parse("tcp://127.0.0.1:3310")
	b, err := os.ReadFile("testdata/metrics-integration.txt")
	if err != nil {
		t.Fatal(err)
	}
	b = bytes.ReplaceAll(b, []byte("__CLAMAV_VERSION__"), []byte(strings.TrimPrefix(parts[0], "ClamAV ")))
	b = bytes.ReplaceAll(b, []byte("__CLAMAV_DB_VERSION__"), []byte(strconv.Itoa(ver)))
	b = bytes.ReplaceAll(b, []byte("__CLAMAV_DB_TIMESTAMP_SECONDS__"), []byte(strconv.FormatInt(tm.Unix(), 10)))
	metricNames := []string{
		"clamav_version",
		"clamav_db_timestamp_seconds",
		"clamav_db_version",
		"clamav_pool_idle_timeout_threads",
		"clamav_pool_max_threads",
		"clamav_pool_state",
		"clamav_pool_queue_length",
		"clamav_up",
	}
	exporter, err := New(address, time.Second, 2, promslog.NewNopLogger())
	if err != nil {
		t.Fatalf("New() = _, %v; want nil", err)
	}
	if err = testutil.CollectAndCompare(exporter, bytes.NewReader(b), metricNames...); err != nil {
		t.Errorf("testutil.CollectAndCompare() = %v; want nil", err)
	}
}

func TestExporter_scrapeSocket(t *testing.T) {
	tests := []struct {
		name       string
		clamd      fakeClamd
		scrapes    int
		expectedOK bool
	}{
		{
			name:       "valid",
			scrapes:    2000,
			expectedOK: true,
		},
		{
			name: "data after END",
			clamd: fakeClamd{
				afterEnd: "4: PONG\000",
			},
			scrapes:    1,
			expectedOK: false,
		},
		{
			name: "no session",
			clamd: fakeClamd{
				raw: map[string]string{
					"PING": "UNKNOWN COMMAND\000",
				},
			},
			scrapes:    1,
			expectedOK: false,
		},
		{
			name: "wrong reply ID",
			clamd: fakeClamd{
				raw: map[string]string{
					"PING": "2: PONG\000",
				},
			},
			scrapes:    1,
			expectedOK: false,
		},
	}
	replies := loadSocketReplies(t, "testdata/3-socket.txt")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.clamd.replies = replies
			address := tt.clamd.start(t)
			exporter, err := New(address, 300*time.Millisecond, 0, promslog.NewNopLogger())
			if err != nil {
				t.Fatalf("New() = _, %v; want nil", err)
			}

			for i := range tt.scrapes {
				if _, actual := exporter.scrapeSocket(); actual != tt.expectedOK {
					t.Fatalf("Exporter.scrapeSocket() = _, %v; want %v (scrape %d)", actual, tt.expectedOK, i)
				}
			}
		})
	}
}

func collect(t *testing.T, c prometheus.Collector) []byte {
	t.Helper()

	reg := prometheus.NewPedanticRegistry()
	if err := reg.Register(c); err != nil {
		t.Fatal(err)
	}

	got, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	enc := expfmt.NewEncoder(&buf, expfmt.NewFormat(expfmt.TypeTextPlain))
	for _, mf := range got {
		if err := enc.Encode(mf); err != nil {
			t.Fatal(err)
		}
	}
	if closer, ok := enc.(expfmt.Closer); ok {
		if err := closer.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

func loadSocketReplies(t *testing.T, file string) map[string]string {
	t.Helper()

	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	parts := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n--\n")
	if len(parts) != 3 {
		t.Fatalf("%s has %d replies; want 3", file, len(parts))
	}

	return map[string]string{
		"PING":    parts[0],
		"VERSION": parts[1],
		"STATS":   parts[2],
	}
}

type fakeClamd struct {
	replies  map[string]string
	raw      map[string]string
	afterEnd string
}

func (f fakeClamd) start(t *testing.T) *url.URL {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		ln.Close()
	})
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}

			go func() {
				defer conn.Close()
				r := bufio.NewReader(conn)
				id := 0
				for {
					cmd, err := r.ReadString(commandTerminator)
					if err != nil {
						return
					}

					cmd = strings.TrimSuffix(strings.TrimPrefix(cmd, "z"), string(commandTerminator))
					switch cmd {
					case "IDSESSION":
						continue
					case "END":
						_, _ = conn.Write([]byte(f.afterEnd))
						return
					}
					id++
					reply, ok := f.raw[cmd]
					if !ok {
						reply = strconv.Itoa(id) + ": " + f.replies[cmd] + string(commandTerminator)
					}
					if _, err := conn.Write([]byte(reply)); err != nil {
						return
					}
				}
			}()
		}
	}()
	return &url.URL{
		Scheme: "tcp",
		Host:   ln.Addr().String(),
	}
}
