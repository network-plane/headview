package network

import (
	"testing"
	"time"
)

func TestTimings_ExtractConnectionDurations(t *testing.T) {
	timings := &Timings{
		CommonTimings: []TimingsCommon{
			{
				DNSLookupTime:     100 * time.Millisecond,
				TCPConnTime:       50 * time.Millisecond,
				TLSHandshakeTime:  75 * time.Millisecond,
				TTFB:             25 * time.Millisecond,
			},
			{
				DNSLookupTime:     80 * time.Millisecond,
				TCPConnTime:       40 * time.Millisecond,
				TLSHandshakeTime:  60 * time.Millisecond,
				TTFB:             20 * time.Millisecond,
			},
		},
	}

	durations := timings.ExtractConnectionDurations()

	expected := []float64{
		0.1, 0.05, 0.075, 0.025, // First connection
		0.08, 0.04, 0.06, 0.02,  // Second connection
	}

	if len(durations) != len(expected) {
		t.Fatalf("Expected %d durations, got %d", len(expected), len(durations))
	}

	for i, expectedVal := range expected {
		if durations[i] != expectedVal {
			t.Errorf("Duration[%d] = %f, want %f", i, durations[i], expectedVal)
		}
	}
}

func TestTimings_ExtractDurations(t *testing.T) {
	timings := &Timings{
		RequestSendingTime:   10 * time.Millisecond,
		ServerProcessingTime: 20 * time.Millisecond,
		ContentTransferTime:  30 * time.Millisecond,
	}

	durations := timings.ExtractDurations()

	expected := []float64{0.01, 0.02, 0.03}

	if len(durations) != len(expected) {
		t.Fatalf("Expected %d durations, got %d", len(expected), len(durations))
	}

	for i, expectedVal := range expected {
		if durations[i] != expectedVal {
			t.Errorf("Duration[%d] = %f, want %f", i, durations[i], expectedVal)
		}
	}
}
