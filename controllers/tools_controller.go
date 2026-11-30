package controllers

import (
	"fmt"
	"net/http"
	"os/exec"
)

// Allowlist of permitted hostnames for ping command
var allowedHostnames = [...]string{"localhost", "127.0.0.1", "::1", "example.com", "google.com"}

// isSafeHostname validates the hostname against the allowlist
func isSafeHostname(hostname string) int {
	for i, h := range allowedHostnames {
		if hostname == h {
			return i
		}
	}
	return -1
}

func PingHost(w http.ResponseWriter, r *http.Request) {
	hostname := r.URL.Query().Get("hostname")
	
	if hostname == "" {
		http.Error(w, "hostname parameter is required", http.StatusBadRequest)
		return
	}

	// Validate hostname against allowlist
	safeHostnameId := isSafeHostname(hostname)
	if safeHostnameId == -1 {
		http.Error(w, "hostname not allowed", http.StatusForbidden)
		return
	}

	// Use only the allowlist value, never raw user input
	cmd := exec.Command("ping", "-c", "1", fmt.Sprintf("%s", allowedHostnames[safeHostnameId]))
	output, err := cmd.CombinedOutput()

	if err != nil {
		fmt.Fprintf(w, "Error: %v\n", err)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write(output)
}
