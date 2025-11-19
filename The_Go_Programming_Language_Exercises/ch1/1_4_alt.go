package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

func main() {
	counts := make(map[string]map[string]int)

	for _, filename := range os.Args[1:] {
		data, err := ioutil.ReadFile(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "dup4: %v\n", err)
			continue
		}

		for _, line := range strings.Split(string(data), "\n") {
			if counts[line] == nil {
				counts[line] = make(map[string]int)
			}
			counts[line][filename]++
		}
	}

	for line, fileMap := range counts {
		if len(fileMap) > 1 {
			fmt.Printf("%s occurs in:\n", line)
			for filename := range fileMap {
				fmt.Println("  ", filename)
			}
		}
	}
}
