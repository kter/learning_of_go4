package main

import (
	"fmt"
	"net/http"
	"time"
)

const TimeLimit time.Duration = 1000 * time.Millisecond

type ServerStatus int

const (
	ServerUnknown ServerStatus = iota
	ServerUp
	ServerDown
)

type site struct {
	url string
	status ServerStatus
}

func main() {
	webSites := []site {
		{url: "https://www.oreilly.co.jp/", status: ServerUnknown},
		{url: "https://musha.com/", status: ServerUnknown},
		{url: "https://marlin-arms.com/", status: ServerUnknown},
		{url: "https://dictjuggler.net/", status: ServerUnknown},
		{url: "http://localhost/", status: ServerUnknown},
	}

	ch := make(chan site)
	defer close(ch)
	client := &http.Client{
		Timeout: time.Duration(TimeLimit),
	}
	for _, site := range webSites {
		go checkWebSite(site, ch, client)
	}

	for i:=0; i<len(webSites); i++ {
		siteResponded := <- ch
		fmt.Printf("%s: %v\n", siteResponded.url, siteResponded.status)
	}
}

func checkWebSite(s site, ch chan<-site, client *http.Client) {
	if _, err := client.Get(s.url); err != nil {
		s.status = ServerDown
	} else {
		s.status = ServerUp
	}
	ch <- s
}

func (ss ServerStatus) String() string {
	switch ss {
		case ServerUnknown:
			return "Unknown"
		case ServerUp:
			return "Up"
		case ServerDown:
			return "Down"
		default:
			return fmt.Sprintf("%d", int(ss))
	}
}