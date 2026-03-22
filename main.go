package main

import (
	"fmt"
	"net/http"
	"time"
)

func pings(w http.ResponseWriter, r *http.Request) {
	//delay
	time.Sleep(5 * time.Second)
	fmt.Fprintf(w,"pong")
}

func main() {
	http.HandleFunc("/ping", pings)
	fmt.Println("Server is running on port 8080...")
	http.ListenAndServe(":8080", nil)
}
