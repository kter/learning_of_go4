package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	webSites := []string{
		"https://www.oreilly.co.jp/",
		"https://musha.com/",
		"https://marlin-arms.com/",
		"https://dictjuggler.net/",
		"http://localhost/",
	}

	client := &http.Client{
		Timeout: 200 * time.Millisecond,
	}
	fmt.Printf("%T\n", client)

	for i, website := range webSites {
		go checkWebsite(website, i, &wg, client)
		wg.Add(1)
	}

	wg.Wait()
}

func checkWebsite(url string, i int, wg *sync.WaitGroup, client *http.Client) {
	defer wg.Done()
	if res, err := client.Get(url); err != nil {
		fmt.Printf("%d %s **Down**\n", i, url)
	} else {
		fmt.Printf("%d %s code: %v\n", i, url, res.Status)
	}
}