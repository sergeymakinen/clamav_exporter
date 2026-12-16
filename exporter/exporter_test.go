package exporter

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/prometheus/common/promslog"
)

func TestMain(m *testing.M) {
	tz = time.UTC
	os.Exit(m.Run())
}

func TestExporter_Collect(t *testing.T) {
	exporter, err := New(nil, 0, 0, promslog.NewNopLogger())
	if err != nil {
		t.Fatalf("New() = _, %v; want nil", err)
	}
	version := "1.2.3"
	exporter.scrape = func(e *Exporter) (m metrics, ok bool) {
		return metrics{
			Version: &version,
			DB: &db{
				Version: 123,
				Time:    "Fri Nov 19 09:19:46 2021",
			},
			Pools: []pool{
				{
					State:   "EXIT",
					Primary: true,
					Threads: threads{
						Live:        new(int64(124)),
						Max:         new(int64(125)),
						IdleTimeout: new(int64(126)),
					},
					Queue: queue{
						Length:  127,
						MinWait: 0.131,
						MaxWait: 0.132,
						AvgWait: 0.133,
					},
				},
			},
			Memory: memory{
				Heap:       new(uint64(128)),
				Mmap:       new(uint64(0)),
				PoolsUsed:  new(uint64(129 * 1024)),
				PoolsTotal: new(uint64(130 * 1024 * 1024)),
			},
		}, true
	}
	b, err := os.ReadFile("testdata/metrics.txt")
	if err != nil {
		t.Fatal(err)
	}
	if err := testutil.CollectAndCompare(exporter, bytes.NewReader(b)); err != nil {
		t.Errorf("testutil.CollectAndCompare() = %v; want nil", err)
	}
}
