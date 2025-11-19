package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	start := time.Now()
	ch := make(chan string)

	for i, url := range os.Args[1:] {
		go fetchToFile(i, url, ch)
	}

	for range os.Args[1:] {
		fmt.Println(<-ch)
	}

	fmt.Printf("Total time: %.2fs\n", time.Since(start).Seconds())
}

func fetchToFile(index int, url string, ch chan<- string) {
	start := time.Now()

	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "http://" + url
	}

	resp, err := http.Get(url)
	if err != nil {
		ch <- fmt.Sprint(err)
		return
	}
	defer resp.Body.Close()

	filename := fmt.Sprintf("output_%d.txt", index)
	file, err := os.Create(filename)
	if err != nil {
		ch <- fmt.Sprintf("cannot create file %s: %v", filename, err)
		return
	}
	defer file.Close()

	nbytes, err := io.Copy(file, resp.Body)
	if err != nil {
		ch <- fmt.Sprintf("while writing to %s: %v", filename, err)
		return
	}

	secs := time.Since(start).Seconds()
	ch <- fmt.Sprintf("%.2fs  %7d bytes  -> %s", secs, nbytes, filename)
}
