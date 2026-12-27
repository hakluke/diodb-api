package main

import (
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

// This will store all of the dioDB data in memory, updated reguarly
var cache atomic.Value // stores string

func cachedData() string {
	if v := cache.Load(); v != nil {
		return v.(string)
	}
	return ""
}

func updateCache() {
	url := "https://raw.githubusercontent.com/disclose/diodb/master/program-list/program-list.json"

	resp, err := http.Get(url)
	if err != nil {
		log.Println("Retrieving data failed: ", err)
	}

	// Read the response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln(err)
	}

	// Update the cache
	cache.Store(string(body))
}

func serveData(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, cachedData())
}

func main() {

	// Update the cache every 60 minutes
	go func() {
		for {
			updateCache()
			time.Sleep(60 * time.Minute)
		}
	}()

	// Serve it as JSON
	http.HandleFunc("/", serveData)
	http.ListenAndServe(":80", nil)

}
