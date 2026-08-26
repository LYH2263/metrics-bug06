package metrics_test

import (
	"context"
	"testing"
	"time"

	"github.com/LYH2263/go-metrics"
	"github.com/LYH2263/go-metrics/internal/labels"
)

func TestBug06_BufferedNotVisible(t *testing.T) {
	col := metrics.New()
	defer col.Close()
	col.Engine().StopBackgroundRollup()
	lbl := map[string]string{"k": "buf-vis"}
	_ = col.Ingest(context.Background(), metrics.Sample{Name: "net", Labels: lbl, Value: 1, Timestamp: time.Now()})
	key := labels.Fingerprint("net", lbl)
	if col.Engine().Visible(key) {
		t.Fatal("buffered entry must not be visible before flush")
	}
}
