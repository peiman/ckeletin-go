// Package render writes machine-readable results using the standard library.
// The command layer sets the mode and name for each sequential CLI invocation.
package render

import (
	"encoding/json"
	"errors"
	"io"
)

// ErrRendered tells the command runner that the caller already wrote an envelope.
var ErrRendered = errors.New("output: result already rendered")

// JSONEnvelope is the standard response wrapper for --output json mode.
// Every command emits exactly one envelope to stdout.
type JSONEnvelope struct {
	Status  string `json:"status"`  // "success" or "error"
	Command string `json:"command"` // full command path without the program name ("check model", "version")
	// unresolvedCommand marshals Command as JSON null. Used when the command
	// was never resolved (the parser boundary). An empty Command otherwise
	// stays an empty string.
	unresolvedCommand bool        `json:"-"`
	Data              interface{} `json:"data"`  // command-specific payload; nil on error
	Error             *JSONError  `json:"error"` // nil on success
}

// JSONError represents a structured error in the JSON envelope.
// Per CKSPEC-OUT-003 the error object is a TOTAL schema {code, message}: both
// keys are always present. Code is a *string so an absent classification
// serializes as JSON null (present-and-null), never omitted — `omitempty` would
// drop the key and break the fixed-key-set contract.
type JSONError struct {
	Message string  `json:"message"`
	Code    *string `json:"code"` // error classification; nil → JSON null
	// Details is a command-specific extension, e.g. a validation report.
	Details any `json:"details,omitempty"`
}

// JSONResponder can be implemented by data types passed to RenderSuccess
// to customize their JSON representation. If the data implements this interface,
// JSONResponse() is used instead of marshaling the data directly.
type JSONResponder interface {
	JSONResponse() interface{}
}

// ResolveJSONData checks if data implements JSONResponder and returns
// the appropriate value for the envelope's Data field.
func ResolveJSONData(data interface{}) interface{} {
	if responder, ok := data.(JSONResponder); ok {
		return responder.JSONResponse()
	}
	return data
}

// WithUnresolvedCommand marks the envelope so Command marshals as JSON null.
// Pre-resolution failures use this when not even a parent command resolved.
func (e JSONEnvelope) WithUnresolvedCommand() JSONEnvelope {
	e.unresolvedCommand = true
	e.Command = ""
	return e
}

// MarshalJSON writes command as null only when the failure is unresolved.
func (e JSONEnvelope) MarshalJSON() ([]byte, error) {
	var command any
	if e.unresolvedCommand {
		command = nil
	} else {
		command = e.Command
	}
	payload := struct {
		Status  string      `json:"status"`
		Command any         `json:"command"`
		Data    interface{} `json:"data"`
		Error   *JSONError  `json:"error"`
	}{
		Status:  e.Status,
		Command: command,
		Data:    e.Data,
		Error:   e.Error,
	}
	return json.Marshal(payload)
}

// Result records a completed envelope for exit handling and the failure audit.
// A short or failed write cannot replace the last complete result.
type Result struct {
	Written      bool
	Status       string
	ErrorMessage string
}

var (
	outputMode  string
	commandName string
	last        Result
)

// SetOutputMode publishes the mode resolved by the command layer.
func SetOutputMode(mode string) { outputMode = mode }

// OutputMode defaults to text until the command selects another mode.
func OutputMode() string {
	if outputMode == "" {
		return "text"
	}
	return outputMode
}

// IsJSONMode reports whether to write a JSON envelope.
func IsJSONMode() bool { return OutputMode() == "json" }

// SetCommandName publishes the resolved command path.
func SetCommandName(name string) { commandName = name }

// CommandName returns the current command identifier.
func CommandName() string { return commandName }

// ResetResult starts a new invocation without changing its mode or name.
func ResetResult() { last = Result{} }

// LastResult returns a copy of the most recently completed result for this invocation.
func LastResult() Result { return last }

// RenderJSON writes one indented envelope followed by a newline.
func RenderJSON(out io.Writer, envelope JSONEnvelope) error {
	encoded, err := json.MarshalIndent(envelope, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	n, err := out.Write(encoded)
	if err != nil {
		return err
	}
	if n != len(encoded) {
		return io.ErrShortWrite
	}
	last = Result{Written: true, Status: envelope.Status}
	if envelope.Error != nil {
		last.ErrorMessage = envelope.Error.Message
	}
	return nil
}
