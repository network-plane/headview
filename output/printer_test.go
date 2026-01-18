package output

import (
	"net/http"
	"testing"
	"time"

	"headview/network"
)

func TestFormatSize(t *testing.T) {
	tests := []struct {
		size     int64
		expected string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1023, "1023 B"},
		{1024, "1.00 KB"},
		{1536, "1.50 KB"},
		{1048576, "1.00 MB"},
		{1073741824, "1.00 GB"},
		{2147483648, "2.00 GB"},
	}

	for _, test := range tests {
		result := FormatSize(test.size)
		if result != test.expected {
			t.Errorf("FormatSize(%d) = %q, want %q", test.size, result, test.expected)
		}
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		duration time.Duration
		expected string
	}{
		{0, "0.00s"},
		{100 * time.Nanosecond, "100.00ns"},
		{1 * time.Microsecond, "1.00µs"},
		{1 * time.Millisecond, "1.00ms"},
		{100 * time.Millisecond, "100.00ms"},
		{1 * time.Second, "1.00s"},
		{1500 * time.Millisecond, "1.50s"},
		{1 * time.Minute, "1.00m"},
	}

	for _, test := range tests {
		result := FormatDuration(test.duration)
		if result != test.expected {
			t.Errorf("FormatDuration(%v) = %q, want %q", test.duration, result, test.expected)
		}
	}
}

func TestPrintVersion(t *testing.T) {
	// We can't easily capture aurora output in tests, so just ensure it doesn't panic
	PrintVersion("1.0.0")
}

func TestPrintResponseInfo(t *testing.T) {
	// Create a mock response
	resp := &http.Response{
		Status:     "200 OK",
		StatusCode: 200,
		Header: http.Header{
			"Last-Modified": []string{"Wed, 21 Oct 2015 07:28:00 GMT"},
			"Content-Type":  []string{"text/html"},
		},
	}

	respInfo := network.ResponseInfo{
		Response:     resp,
		URL:          "https://example.com",
		ContentSize:  1024,
		StartTime:    time.Now(),
	}

	// Test without headers
	PrintResponseInfo(respInfo, false, false)

	// Test with headers
	PrintResponseInfo(respInfo, false, true)
}

func TestPrintConnectionTiming(t *testing.T) {
	timing := network.TimingsCommon{
		ConnectionReused:     false,
		LocalAddr:           "127.0.0.1:12345",
		RemoteAddr:          "93.184.216.34:443",
		DNSLookupTime:       50 * time.Millisecond,
		TCPConnTime:         30 * time.Millisecond,
		TLSHandshakeTime:    40 * time.Millisecond,
		TLSVersion:          "TLS 1.3",
		TLSCipherSuite:      "TLS13-AES-128-GCM-SHA256",
		TLSResumption:       false,
		WaitingForServerTime: 20 * time.Millisecond,
		TTFB:                15 * time.Millisecond,
		Protocol:            "HTTPS",
		HTTPVersion:         "HTTP/2",
	}

	PrintConnectionTiming(1, timing)
}

func TestPrintResourceSizes(t *testing.T) {
	resources := network.ResourceMap{
		"text/html": {
			{URL: "https://example.com", Size: 1024, Type: "text/html"},
			{URL: "https://example.com/page2", Size: 512, Type: "text/html"},
		},
		"text/css": {
			{URL: "https://example.com/style.css", Size: 256, Type: "text/css"},
		},
		"image/png": {
			{URL: "https://example.com/image.png", Size: 2048, Type: "image/png"},
		},
	}

	PrintResourceSizes(resources)
}

func TestPrintCombinedTimingStats(t *testing.T) {
	timings := &network.Timings{
		CommonTimings: []network.TimingsCommon{
			{
				DNSLookupTime:     50 * time.Millisecond,
				TCPConnTime:       30 * time.Millisecond,
				TLSHandshakeTime:  40 * time.Millisecond,
				TTFB:             20 * time.Millisecond,
			},
			{
				DNSLookupTime:     45 * time.Millisecond,
				TCPConnTime:       25 * time.Millisecond,
				TLSHandshakeTime:  35 * time.Millisecond,
				TTFB:             15 * time.Millisecond,
			},
		},
		RequestSendingTime:   10 * time.Millisecond,
		ServerProcessingTime: 50 * time.Millisecond,
		ContentTransferTime:  100 * time.Millisecond,
		TotalRequestTime:     160 * time.Millisecond,
	}

	PrintCombinedTimingStats(timings)
}
