package docs

import (
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"strings"

	"github.com/peiman/ckeletin-go/.ckeletin/pkg/render"
	"github.com/rs/zerolog/log"
)

// documentAudit measures the rendered bytes without retaining another copy.
type documentAudit struct {
	digest hash.Hash
	size   int
}

func newDocumentAudit() *documentAudit {
	return &documentAudit{digest: sha256.New()}
}

func (a *documentAudit) Write(p []byte) (int, error) {
	n, err := a.digest.Write(p)
	a.size += n
	return n, err
}

func (a *documentAudit) delivered(cfg Config) {
	destination := cfg.OutputFile
	if destination == "" {
		destination = "stdout"
	}
	log.Debug().
		Str("command", render.CommandName()).
		Str("component", "docs").
		Str("format", strings.ToLower(cfg.OutputFormat)).
		Str("destination", destination).
		Int("content_bytes", a.size).
		Str("sha256", hex.EncodeToString(a.digest.Sum(nil))).
		Msg("Documentation delivered")
}
