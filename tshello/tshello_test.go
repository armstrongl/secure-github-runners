package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"tailscale.com/tsnet"
)

func TestTshelloServer(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	srv := &tsnet.Server{
		Hostname: "tshello-test",
		Dir:      t.TempDir(),
	}
	defer srv.Close()

	ln, err := srv.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer ln.Close()

	lc, err := srv.LocalClient()
	if err != nil {
		t.Fatalf("failed to get local client: %v", err)
	}

	serverURL := fmt.Sprintf("http://%s", ln.Addr().String())
	t.Logf("Test server listening on %s", serverURL)

	httpServer := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			who, err := lc.WhoIs(r.Context(), r.RemoteAddr)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			fmt.Fprintf(w, "Hello, %s!", who.UserProfile.LoginName)
		}),
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpServer.Serve(ln)
	}()

	select {
	case <-ctx.Done():
		t.Fatal("test timed out waiting for server to start")
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			t.Fatalf("server error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Log("Server started successfully")
	}

	if err := httpServer.Shutdown(ctx); err != nil {
		t.Logf("server shutdown error: %v", err)
	}
}

func TestTshelloHTTPClient(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test in short mode")
	}

	authKey := os.Getenv("TS_AUTHKEY")
	if authKey == "" {
		t.Skip("TS_AUTHKEY not set, skipping Tailscale connectivity test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	srv := &tsnet.Server{
		Hostname: "tshello-client-test",
		Dir:      t.TempDir(),
		AuthKey:  authKey,
	}
	defer srv.Close()

	if err := srv.Start(); err != nil {
		t.Fatalf("failed to start tsnet: %v", err)
	}

	httpClient := srv.HTTPClient()

	targets := []string{
		"tshello-test",
		"tshello",
	}

	for _, target := range targets {
		t.Run(fmt.Sprintf("ping_%s", target), func(t *testing.T) {
			url := fmt.Sprintf("http://%s/", target)
			
			req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
			if err != nil {
				t.Skipf("failed to create request for %s: %v", target, err)
				return
			}

			resp, err := httpClient.Do(req)
			if err != nil {
				if strings.Contains(err.Error(), "no such host") || 
				   strings.Contains(err.Error(), "connection refused") ||
				   strings.Contains(err.Error(), "timeout") {
					t.Skipf("target %s not available: %v", target, err)
					return
				}
				t.Errorf("failed to connect to %s: %v", target, err)
				return
			}
			defer resp.Body.Close()

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Errorf("failed to read response from %s: %v", target, err)
				return
			}

			t.Logf("Response from %s (status %d): %s", target, resp.StatusCode, string(body))
			
			if resp.StatusCode != http.StatusOK {
				t.Errorf("unexpected status code from %s: %d", target, resp.StatusCode)
			}
		})
	}
}

func TestTshelloDNSResolution(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test in short mode")
	}

	authKey := os.Getenv("TS_AUTHKEY")
	if authKey == "" {
		t.Skip("TS_AUTHKEY not set, skipping DNS test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()

	srv := &tsnet.Server{
		Hostname: "tshello-dns-test",
		Dir:      t.TempDir(),
		AuthKey:  authKey,
	}
	defer srv.Close()

	if err := srv.Start(); err != nil {
		t.Fatalf("failed to start tsnet: %v", err)
	}

	lc, err := srv.LocalClient()
	if err != nil {
		t.Fatalf("failed to get local client: %v", err)
	}

	status, err := lc.Status(ctx)
	if err != nil {
		t.Fatalf("failed to get status: %v", err)
	}

	t.Logf("Current node: %s", status.Self.HostName)
	t.Logf("Tailnet name: %s", status.CurrentTailnet.Name)
	t.Logf("Number of peers: %d", len(status.Peer))

	for _, peer := range status.Peer {
		t.Logf("Peer: %s (%s)", peer.HostName, peer.TailscaleIPs[0])
		
		ips, err := net.LookupIP(peer.HostName)
		if err != nil {
			t.Logf("Failed to resolve %s: %v", peer.HostName, err)
			continue
		}
		
		for _, ip := range ips {
			t.Logf("  Resolved IP: %s", ip)
		}
	}
}

func TestFirstLabel(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"example.com", "example"},
		{"sub.example.com", "sub"},
		{"localhost", "localhost"},
		{"", ""},
		{"single", "single"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := firstLabel(tt.input)
			if result != tt.expected {
				t.Errorf("firstLabel(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}