package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)
func main() {
	totalreq:=int(1e6);

	con:=500;
	var wg sync.WaitGroup
	jobs:=make(chan int,totalreq)
	
	start:=time.Now()
	for i:=0;i<totalreq;i++{
		go func() {
			resp, err := http.Get("http://localhost:8080/ping")
			if err != nil {
				fmt.Println("Error making request:", err)
				return
			}
			defer resp.Body.Close()
			fmt.Println("Response received with status code:", resp.StatusCode)
		}()

	}
	dur:=time.Since(start)
	//requests
	fmt.Println("total req",totalreq)
	//time
	fmt.Println("duration taken",dur)
	//req/sec
	fmt.Printf("req/sec: %.2f\n", float64(totalreq)/dur.Seconds())


}