//go:build ignore

package main

import (
	"log"
	"time"

	"github.com/5nord/template"
)

func main() {

	if err := template.Generate(".", map[string]any{
		"now": func() string {
			return time.Now().Format(time.DateTime)
		},
	}, nil); err != nil {
		log.Fatal(err)
	}
}
