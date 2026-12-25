// download is a command-line tool to download a file from a URL
// usage: download [-timeout duration] url filename
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func main() {
	dir := flag.String("dir", ".", "directory to save file")
	timeout := flag.Duration("timeout", 30*time.Second, "timeout for download")
	flag.Parse()
	args := flag.Args()
	if len(args) != 2 {
		log.Fatal("usage: download [-timeout duration] url filename")
	}
	url, filename := args[0], args[1]
	// always set a timeout when making an HTTP request
	c := http.Client{Timeout: *timeout}
	
	dstPath := filepath.Join(*dir, filename)
	if err := downloadAndSave(context.TODO(), &c, url, dstPath); err != nil {
		log.Fatal(err)
	}
}

func downloadAndSave(ctx context.Context, c *http.Client, url, dst string) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("creating request: GET %q: %v", url, err)
	}
	// Do serialized an http.Request, sends it to the server
	// and then deserialized the response to an http.Response
	resp, err := c.Do(req)

	if err != nil { 
		return fmt.Errorf("request: %v", err)
	}
	defer resp.Body.Close() // always close response bodies
	
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("response status: %s", resp.Status)
	}
	// at this point there is a successful response

	dstFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("creating file: %v", err)
	}
	defer dstFile.Close()
	if _, err := io.Copy(dstFile, resp.Body); err != nil {
		return fmt.Errorf("copying response to file: %v", err)
	}
	return nil
}
