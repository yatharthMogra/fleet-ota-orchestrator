package kafka

import "testing"

func TestBackoffWithJitterGrowth(t *testing.T) {
	first := backoffWithJitter(1)
	second := backoffWithJitter(2)
	if second <= first/2 {
		t.Fatalf("expected second backoff to generally increase")
	}
}
