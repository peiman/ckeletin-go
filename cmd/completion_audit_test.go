package cmd

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"testing"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/require"
)

type shortScriptWriter struct{}

func (shortScriptWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestCompletionAudit(t *testing.T) {
	var audit bytes.Buffer
	before := log.Logger
	level := zerolog.GlobalLevel()
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	log.Logger = zerolog.New(&audit)
	t.Cleanup(func() {
		log.Logger = before
		zerolog.SetGlobalLevel(level)
		completionCmd.SetOut(nil)
	})
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		t.Run(shell, func(t *testing.T) {
			audit.Reset()
			var script bytes.Buffer
			completionCmd.SetOut(&script)
			require.NoError(t, completionCmd.RunE(completionCmd, []string{shell}))
			require.NotEmpty(t, script.Bytes())
			var event map[string]any
			require.NoError(t, json.Unmarshal(audit.Bytes(), &event))
			require.Equal(t, "Completion delivered", event["message"])
			require.Equal(t, "completion", event["command"])
			require.Equal(t, "stdout", event["destination"])
			require.Equal(t, shell, event["format"])
			require.Equal(t, float64(script.Len()), event["content_bytes"])
			require.Equal(t, fmt.Sprintf("%x", sha256.Sum256(script.Bytes())), event["sha256"])

			audit.Reset()
			completionCmd.SetOut(shortScriptWriter{})
			require.ErrorIs(t, completionCmd.RunE(completionCmd, []string{shell}), io.ErrShortWrite)
			require.Empty(t, audit.String())
		})
	}
}
