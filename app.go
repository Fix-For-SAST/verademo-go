package main

import (
	"net/http"
	"go-cwe78-01/controllers"
)

func main() {
	http.HandleFunc("/ping", controllers.PingHost)

	println("Server running at http://localhost:8080/ping?hostname=8.8.8.8")
	http.ListenAndServe(":8080", nil)
}
