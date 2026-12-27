package network

import (
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"testing"
	"testing/synctest"
	"time"
)

func TestAddDefaultProtocol(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"example.com", "https://example.com"},
		{"http://example.com", "http://example.com"},
		{"https://example.com", "https://example.com"},
		{"", "https://"},
		{"ftp://example.com", "https://ftp://example.com"}, // Function only handles http/https protocols
	}

	for _, test := range tests {
		result := AddDefaultProtocol(test.input)
		if result != test.expected {
			t.Errorf("AddDefaultProtocol(%q) = %q, want %q", test.input, result, test.expected)
		}
	}
}

func TestCreateHTTPClient(t *testing.T) {
	client := CreateHTTPClient()

	if client == nil {
		t.Fatal("CreateHTTPClient returned nil")
	}

	if client.Timeout != 30*time.Second {
		t.Errorf("Expected timeout of 30s, got %v", client.Timeout)
	}

	transport := client.Transport.(*http.Transport)
	if transport.TLSClientConfig == nil {
		t.Error("TLS config should not be nil")
	}

	if !transport.TLSClientConfig.InsecureSkipVerify {
		t.Error("Expected InsecureSkipVerify to be true")
	}
}

func TestGetTLSVersion(t *testing.T) {
	tests := []struct {
		version  uint16
		expected string
	}{
		{0x0301, "TLS 1.0"},
		{0x0302, "TLS 1.1"},
		{0x0303, "TLS 1.2"},
		{0x0304, "TLS 1.3"},
		{0x1234, "Unknown (0x1234)"},
	}

	for _, test := range tests {
		result := getTLSVersion(test.version)
		if result != test.expected {
			t.Errorf("getTLSVersion(%d) = %q, want %q", test.version, result, test.expected)
		}
	}
}

func TestGetTLSCipherSuite(t *testing.T) {
	tests := []struct {
		cipher   uint16
		expected string
	}{
		{0xc02f, "ECDHE-RSA-AES128-GCM-SHA256"},
		{0xc030, "ECDHE-RSA-AES256-GCM-SHA384"},
		{0x1301, "TLS13-AES-128-GCM-SHA256"},
		{0x1302, "TLS13-AES-256-GCM-SHA384"},
		{0x1234, "Unknown (0x1234)"},
	}

	for _, test := range tests {
		result := getTLSCipherSuite(test.cipher)
		if result != test.expected {
			t.Errorf("getTLSCipherSuite(%d) = %q, want %q", test.cipher, result, test.expected)
		}
	}
}

func TestPerformGetRequest(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello, World!"))
	}))
	defer server.Close()

	client := CreateHTTPClient()
	timings, responses, err := PerformGetRequest(client, server.URL, false)

	if err != nil {
		t.Fatalf("PerformGetRequest failed: %v", err)
	}

	if len(responses) == 0 {
		t.Error("Expected at least one response")
	}

	if timings == nil {
		t.Error("Expected timings to be non-nil")
	}

	if responses[0].URL != server.URL {
		t.Errorf("Expected URL %s, got %s", server.URL, responses[0].URL)
	}
}

func TestPerformGetSize(t *testing.T) {
	// Create a test server with HTML containing resources
	html := `
	<html>
	<head>
		<link rel="stylesheet" href="/style.css">
		<script src="/script.js"></script>
	</head>
	<body>
		<img src="/image.png" alt="test image">
		<p>Hello World!</p>
	</body>
	</html>`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(html))
		case "/style.css":
			w.Header().Set("Content-Type", "text/css")
			w.Write([]byte("body { color: red; }"))
		case "/script.js":
			w.Header().Set("Content-Type", "application/javascript")
			w.Write([]byte("console.log('test');"))
		case "/image.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write([]byte("fake png data"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := CreateHTTPClient()
	resources, err := PerformGetSize(client, server.URL, 2)

	if err != nil {
		t.Fatalf("PerformGetSize failed: %v", err)
	}

	if len(resources) == 0 {
		t.Error("Expected resources to be found")
	}

	// Should find at least the HTML page
	found := false
	for contentType := range resources {
		if contentType == "text/html" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected to find text/html content type")
	}
}

// timedTransport drives the trace with a virtual clock so no wall-clock tolerance is needed.
type timedTransport struct{}

func (timedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	trace := httptrace.ContextClientTrace(req.Context())
	time.Sleep(15 * time.Millisecond)
	trace.GotConn(httptrace.GotConnInfo{Reused: true})
	time.Sleep(2 * time.Millisecond)
	trace.WroteRequest(httptrace.WroteRequestInfo{})
	time.Sleep(40 * time.Millisecond)
	trace.GotFirstResponseByte()
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
}

func TestRequestSendingExcludesConnectionAndServerWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := &http.Client{Transport: timedTransport{}}
		stats, responses, err := PerformGetRequest(client, "http://example.test", false)
		if err != nil {
			t.Fatal(err)
		}
		if stats.RequestSendingTime != 2*time.Millisecond || responses[0].RequestSendingTime != 2*time.Millisecond {
			t.Errorf("sending: summary %s, response %s, want 2ms", stats.RequestSendingTime, responses[0].RequestSendingTime)
		}
		if stats.ServerProcessingTime != 40*time.Millisecond || stats.CommonTimings[0].WaitingForServerTime != 40*time.Millisecond {
			t.Errorf("server wait: summary %s, connection %s, want 40ms", stats.ServerProcessingTime, stats.CommonTimings[0].WaitingForServerTime)
		}
		if stats.TotalRequestTime != 57*time.Millisecond {
			t.Errorf("total: %s, want 57ms", stats.TotalRequestTime)
		}
	})
}
