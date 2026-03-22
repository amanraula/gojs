package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	totalreq := int(10)
	start := time.Now()
	for i := 0; i < totalreq; i++ {
		func() {
			resp, err := http.Get("http://localhost:8080/ping")
			if err != nil {
				fmt.Println("Error making request:", err)
				return
			}
			defer resp.Body.Close()
			fmt.Println(i, "-Response received with status code:", resp.StatusCode)
		}()

	}
	dur := time.Since(start)
	//requests
	fmt.Println("total req", totalreq)
	//time
	fmt.Println("duration taken", dur)
	//req/sec
	fmt.Printf("req/sec: %.2f\n", float64(totalreq)/dur.Seconds())

}
