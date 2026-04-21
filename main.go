package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	resp, err := http.Get("https://www.google.com")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// #1 - read all at once
	// bs := make([]byte, 99999)
	// resp.Body.Read(bs)
	// fmt.Println(string(bs))

	// #2 - read in chunks
	// io.Copy(os.Stdout, resp.Body)

	// #3 - logWriter
	lw := logWriter{}
	io.Copy(lw, resp.Body)
}

// Custom log writer
type logWriter struct{}

func (logWriter) Write(p []byte) (n int, err error) {
	fmt.Println(string(p))

	return len(p), nil
}
