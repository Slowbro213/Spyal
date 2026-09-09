package register

import (
	"bytes"
	"go/format"
	"os"
	"text/template"
)

const generatedFileMode = 0o600

// writeGoFile renders tmpl and writes the result gofmt'd. Generated Go that is
// not formatted shows up as spurious diffs every time the generator runs.
func writeGoFile(path string, tmpl *template.Template, data any) error {
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return err
	}
	return writeFormatted(path, buf.Bytes())
}

func writeFormatted(path string, src []byte) error {
	formatted, err := format.Source(src)
	if err != nil {
		// Write the unformatted source anyway so the compiler can point at
		// whatever is wrong with the template.
		formatted = src
	}
	return os.WriteFile(path, formatted, os.FileMode(generatedFileMode))
}
