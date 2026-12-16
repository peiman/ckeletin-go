// internal/docs/json.go
//
// Machine-readable output mode for documentation generation (CKSPEC-OUT-002).
// The generated documentation is wrapped as the data payload of the standard
// success envelope (CKSPEC-OUT-003) instead of being streamed as raw text.

package docs

import (
	"bytes"
	"io"
	"strings"

	"github.com/peiman/ckeletin-go/.ckeletin/pkg/render"
)

// Result is the data payload of the JSON envelope emitted by GenerateJSON.
type Result struct {
	// Format is the documentation format that was generated (markdown or yaml).
	Format string `json:"format"`
	// OutputFile is set when the documentation was written to a file.
	OutputFile string `json:"output_file,omitempty"`
	// Content carries the generated documentation when no output file is set.
	Content string `json:"content,omitempty"`
}

// GenerateJSON produces the documentation and emits it to w as the data of a
// standard success envelope (CKSPEC-OUT-003). When an output file is
// configured, the documentation is written to that file as in text mode and
// the envelope reports the file path instead of inlining the content.
//
// On error nothing is written to w: the error path in main renders the single
// error envelope, preserving the one-envelope-per-command contract.
func (g *Generator) GenerateJSON(w io.Writer) error {
	result := Result{Format: strings.ToLower(g.cfg.OutputFormat), OutputFile: g.cfg.OutputFile}
	var audit *documentAudit
	if result.OutputFile != "" {
		// File delivery is complete after close, even if the receipt later fails.
		if err := g.Generate(); err != nil {
			return err
		}
	} else {
		var buf bytes.Buffer
		audit = newDocumentAudit()
		if err := g.generate(&buf, audit); err != nil {
			return err
		}
		result.Content = buf.String()
	}

	if err := render.RenderJSON(w, render.JSONEnvelope{
		Status:  "success",
		Command: render.CommandName(),
		Data:    result,
	}); err != nil {
		return err
	}
	if audit != nil {
		audit.delivered(g.cfg)
	}
	return nil
}
