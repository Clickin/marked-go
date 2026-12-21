//go:build conformance

// Command compare returns the indices of byte mismatches in each oracle batch.
package main

import (
	"encoding/json"
	"io"
	"log"
	"os"

	"github.com/Clickin/marked-go"
)

// A panic also fails conformance. Let the driver reduce it and record the
// source; the ordinary Go regression test will reproduce the panic.
func matches(source, html string, breaks bool) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	return marked.Parse(source, marked.Options{Breaks: breaks}) == html
}

func main() {
	in, out := json.NewDecoder(os.Stdin), json.NewEncoder(os.Stdout)
	var cases []struct {
		Source, HTML string
		Options      struct{ Breaks bool }
	}
	for {
		if err := in.Decode(&cases); err == io.EOF {
			return
		} else if err != nil {
			log.Fatal(err)
		}
		failed := []int{}
		for i, tc := range cases {
			if !matches(tc.Source, tc.HTML, tc.Options.Breaks) {
				failed = append(failed, i)
			}
		}
		if err := out.Encode(failed); err != nil {
			log.Fatal(err)
		}
	}
}
