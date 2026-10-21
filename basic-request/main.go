package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
)

func main() {
	const method = "GET"
	{

	fmt.Println("Showing building request headers")	
	const eblogUrl = "https://eblog.fly.dev/index.html"
	var body io.Reader = nil
	req, err := http.NewRequestWithContext(context.TODO(), method, eblogUrl, body)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Add("accept-encoding", "gzip")
	req.Header.Add("Accept-encoding", "deflate")
	req.Header.Set("User-Agent", "eblog/1.0")
	req.Header.Set("some-key", "a value")
	req.Header.Set("SOME-key", "somevalue") // wiill override some-key because of set
	req.Write(os.Stdout)
	}
	{
	// url values
	fmt.Println("Showing encoding of url params")	
	v := make(url.Values)
	v.Add("q", `"of Emrakul"`)
	v.Add("order", "released")
	v.Add("dir", "asc")
	const path = "https://scryfall.com/search"
	dst := path + "?" + v.Encode() // encode will escape values for us
	req, err := http.NewRequestWithContext(context.TODO(), method, dst, nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Write(os.Stdout)
	}
	
}
