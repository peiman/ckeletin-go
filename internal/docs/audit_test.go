package docs

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/peiman/ckeletin-go/.ckeletin/pkg/config"
	"github.com/peiman/ckeletin-go/.ckeletin/pkg/render"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/require"
)

func TestDocumentAudit(t *testing.T) {
	var audit bytes.Buffer
	before := log.Logger
	log.Logger = zerolog.New(&audit)
	render.SetCommandName("docs config")
	t.Cleanup(func() { log.Logger = before; render.SetCommandName("") })
	for _, tc := range []struct {
		name       string
		json, file bool
	}{
		{"text", false, false}, {"json", true, false}, {"text file", false, true}, {"json file", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			audit.Reset()
			var buf bytes.Buffer
			dest := "stdout"
			cfg := Config{OutputFormat: FormatMarkdown, Writer: &buf, Registry: config.Registry}
			if tc.file {
				dest = filepath.Join(t.TempDir(), "doc.md")
				cfg.OutputFile = dest
			}
			g := NewGenerator(cfg)
			if tc.json {
				require.NoError(t, g.GenerateJSON(&buf))
			} else {
				require.NoError(t, g.Generate())
			}
			content := buf.Bytes()
			if tc.file {
				data, err := os.ReadFile(dest)
				require.NoError(t, err)
				content = data
			} else if tc.json {
				_, data := decodeEnvelope(t, buf.Bytes())
				content = []byte(data.Content)
			}
			require.NotEmpty(t, content)
			var entries []map[string]any
			dec := json.NewDecoder(&audit)
			for dec.More() {
				var event map[string]any
				require.NoError(t, dec.Decode(&event))
				if event["message"] == "Documentation delivered" {
					entries = append(entries, event)
				}
			}
			require.Len(t, entries, 1)
			e := entries[0]
			require.Equal(t, "docs config", e["command"])
			require.Equal(t, dest, e["destination"])
			require.Equal(t, FormatMarkdown, e["format"])
			require.Equal(t, float64(len(content)), e["content_bytes"])
			require.Equal(t, fmt.Sprintf("%x", sha256.Sum256(content)), e["sha256"])
		})
	}
	t.Run("failed envelope", func(t *testing.T) {
		audit.Reset()
		g := NewGenerator(Config{OutputFormat: FormatMarkdown, Registry: config.Registry})
		r, w := io.Pipe()
		require.NoError(t, r.Close())
		defer w.Close()
		require.Error(t, g.GenerateJSON(w))
		require.NotContains(t, audit.String(), "Documentation delivered")
		require.NotContains(t, audit.String(), "Documentation generated in JSON output mode")
	})
}
