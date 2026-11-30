package controllers

import (
	"fmt"
	"net/http"
	"os/exec"
)

func PingHost(w http.ResponseWriter, r *http.Request) {
	hostname := r.URL.Query().Get("hostname")
	
	if hostname == "" {
		http.Error(w, "hostname parameter is required", http.StatusBadRequest)
		return
	}

	cmd := exec.Command("ping", "-c", "1", hostname)
	output, err := cmd.CombinedOutput()

	if err != nil {
		fmt.Fprintf(w, "Error: %v\n", err)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write(output)
}
