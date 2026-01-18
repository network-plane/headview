package network

import (
	"testing"
)

// BenchmarkAddDefaultProtocol benchmarks the URL protocol addition function
func BenchmarkAddDefaultProtocol(b *testing.B) {
	testURLs := []string{
		"example.com",
		"https://example.com",
		"http://example.com",
		"ftp://example.com",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, url := range testURLs {
			AddDefaultProtocol(url)
		}
	}
}

// BenchmarkCreateHTTPClient benchmarks HTTP client creation
func BenchmarkCreateHTTPClient(b *testing.B) {
	for i := 0; i < b.N; i++ {
		CreateHTTPClient()
	}
}

// BenchmarkGetTLSVersion benchmarks TLS version string conversion
func BenchmarkGetTLSVersion(b *testing.B) {
	versions := []uint16{0x0301, 0x0302, 0x0303, 0x0304}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, version := range versions {
			getTLSVersion(version)
		}
	}
}

// BenchmarkGetTLSCipherSuite benchmarks TLS cipher suite string conversion
func BenchmarkGetTLSCipherSuite(b *testing.B) {
	ciphers := []uint16{
		0xc02f, 0xc030, 0x1301, 0x1302, 0x1234,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, cipher := range ciphers {
			getTLSCipherSuite(cipher)
		}
	}
}
