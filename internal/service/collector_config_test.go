package service

import (
	"errors"
	"testing"
	"time"
)

func TestCollectorConfigAsksOnceAndForgetsWhenTold(t *testing.T) {
	config := NewCollectorConfig()
	loads := 0
	load := func() (int, error) { loads++; return loads, nil }

	for range 3 {
		if got, _ := recall(config, "site|A", load); got != 1 {
			t.Fatalf("recalled %d, want the first answer", got)
		}
	}
	config.Forget()
	if got, _ := recall(config, "site|A", load); got != 2 {
		t.Fatalf("after Forget got %d: a revoked key would go on working", got)
	}
	config.entries["site|A"] = remembered{value: 2, expires: time.Now().Add(-time.Second)}
	if got, _ := recall(config, "site|A", load); got != 3 {
		t.Fatalf("an expired answer was used: %d", got)
	}
}

func TestCollectorConfigKeepsNeitherFailuresNorStaleReads(t *testing.T) {
	config := NewCollectorConfig()
	if _, err := recall(config, "k", func() (int, error) { return 0, errors.New("down") }); err == nil {
		t.Fatal("the failure was swallowed")
	}
	// The change lands while the old value is being read. Keeping what was read
	// would bring the old value back after it was replaced.
	if got, _ := recall(config, "k", func() (int, error) { config.Forget(); return 1, nil }); got != 1 {
		t.Fatalf("got %d", got)
	}
	if got, _ := recall(config, "k", func() (int, error) { return 2, nil }); got != 2 {
		t.Fatalf("a value read before the change was kept: %d", got)
	}
	var none *CollectorConfig
	none.Forget()
	if got, _ := recall(none, "k", func() (int, error) { return 7, nil }); got != 7 {
		t.Fatalf("without a cache got %d", got)
	}
}
