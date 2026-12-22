package sync

import (
	"testing"
	"time"
)

func TestProductionJitterUsesUnit(t *testing.T) {
	w := New(nil, nil, nil, 1)
	if w.randFloat == nil {
		t.Fatal("missing sampler")
	}
	seen := map[time.Duration]bool{}
	for i := 0; i < 40; i++ {
		d := JitteredInterval(DefaultInterval, DefaultJitter, w.randFloat())
		if d < DefaultInterval-DefaultJitter || d > DefaultInterval+DefaultJitter {
			t.Fatalf("interval %s", d)
		}
		seen[d] = true
	}
	if len(seen) < 2 {
		t.Fatal("production jitter stayed constant")
	}
	for i := 0; i < 20; i++ {
		u := Unit()
		if u < 0 || u > 1 {
			t.Fatal(u)
		}
	}
}

func TestFeedIntervalBounds(t *testing.T) {
	if JitteredInterval(FeedInterval, FeedJitter, 0) != 50*time.Minute {
		t.Fatal("low")
	}
	if JitteredInterval(FeedInterval, FeedJitter, 1) != 70*time.Minute {
		t.Fatal("high")
	}
	for i := 0; i < 20; i++ {
		d := JitteredInterval(FeedInterval, FeedJitter, Unit())
		if d < 50*time.Minute || d > 70*time.Minute {
			t.Fatal(d)
		}
	}
}
