package render

import (
	"bytes"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type result string

func (r result) JSONResponse() any { return string(r) }

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestJSONResult(t *testing.T) {
	ResetResult()
	t.Cleanup(ResetResult)
	t.Cleanup(func() { SetOutputMode(""); SetCommandName("") })
	require.Equal(t, "text", OutputMode())
	SetOutputMode("json")
	SetCommandName("admin show")
	assert.True(t, IsJSONMode())
	var b bytes.Buffer
	env := JSONEnvelope{Status: "success", Command: CommandName(), Data: ResolveJSONData(result("ok"))}
	require.NoError(t, RenderJSON(&b, env))
	require.JSONEq(t, `{"status":"success","command":"admin show","data":"ok","error":null}`, b.String())
	require.Equal(t, Result{Written: true, Status: "success"}, LastResult())
	b.Reset()
	env = JSONEnvelope{Status: "error", Error: &JSONError{Message: "unknown"}}.WithUnresolvedCommand()
	require.NoError(t, RenderJSON(&b, env))
	require.JSONEq(t, `{"status":"error","command":null,"data":null,"error":{"message":"unknown","code":null}}`, b.String())
	require.Equal(t, Result{Written: true, Status: "error", ErrorMessage: "unknown"}, LastResult())
}

func TestIncompleteEnvelopeIsNotRecorded(t *testing.T) {
	ResetResult()
	t.Cleanup(ResetResult)
	broken := JSONEnvelope{Status: "success", Data: ResolveJSONData(make(chan int))}
	require.Error(t, RenderJSON(io.Discard, broken))
	require.ErrorIs(t, RenderJSON(shortWriter{}, JSONEnvelope{}), io.ErrShortWrite)
	r, w := io.Pipe()
	require.NoError(t, r.Close())
	t.Cleanup(func() { _ = w.Close() })
	require.ErrorIs(t, RenderJSON(w, JSONEnvelope{}), io.ErrClosedPipe)
	assert.Equal(t, Result{}, LastResult())
}
