// Package templates provides convenience functions for generating files from
// templates.
package templates

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// Generate evaluates all .tmpl files in the given directory and writes the
// output to files with the .tmpl suffix removed.
//
// All files with .go suffix will additionally be formatted with go/format.
//
// The funcs and data arguments are passed to the template engine.
func Generate(path string, funcs template.FuncMap, data any) error {
	files, err := filepath.Glob(filepath.Join(path, "*.tmpl"))
	if err != nil {
		return err
	}

	var gerr error

	for _, file := range files {
		t, err := template.New(file).Funcs(funcs).ParseFiles(file)
		if err != nil {
			gerr = errors.Join(gerr, fmt.Errorf("%s: %w", file, err))
			continue
		}

		var buf bytes.Buffer
		if err := t.ExecuteTemplate(&buf, filepath.Base(file), data); err != nil {
			gerr = errors.Join(gerr, fmt.Errorf("%s: %w", file, err))
			continue
		}

		b := buf.Bytes()
		dest := strings.TrimSuffix(file, ".tmpl")
		if strings.HasSuffix(dest, ".go") {
			var b2 []byte
			b2, err = format.Source(b)
			// Report formatting errors after writing the file.
			if err == nil {
				b = b2
			}
		}
		if err := os.WriteFile(dest, b, 0644); err != nil {
			gerr = errors.Join(gerr, fmt.Errorf("%s: %w", dest, err))
			continue
		}

		// Report formatting errors after writing the file
		if err != nil {
			gerr = errors.Join(gerr, err)
		}
	}
	return gerr
}
