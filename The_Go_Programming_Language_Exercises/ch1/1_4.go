package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

func contains(list []string, item string) bool {
	for _, v := range list {
		if v == item {
			return true
		}
	}
	return false
}

func main() {
	counts := make(map[string][]string)

	for _, filename := range os.Args[1:] {
		data, err := ioutil.ReadFile(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "dup4: %v\n", err)
			continue
		}

		for _, line := range strings.Split(string(data), "\n") {
			if line == "" {
				continue
			}

			if !contains(counts[line], filename) {
				counts[line] = append(counts[line], filename)
			}
		}
	}

	for line, files := range counts {
		if len(files) > 1 {
			fmt.Printf("%d files\t%s\t%v\n", len(files), line, files)
		}
	}
}
