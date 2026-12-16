// internal/ui/validation_test.go

package ui

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/peiman/ckeletin-go/.ckeletin/pkg/config/validator"
	"github.com/peiman/ckeletin-go/.ckeletin/pkg/output"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderValidationJSON_Success(t *testing.T) {
	output.SetCommandName("validate")
	defer output.SetCommandName("")

	result := &validator.Result{
		Valid:      true,
		ConfigFile: "/tmp/config.yaml",
	}

	var buf bytes.Buffer
	err := RenderValidationJSON(&buf, result, nil)
	require.NoError(t, err)

	var envelope output.JSONEnvelope
	require.NoError(t, json.Unmarshal(buf.Bytes(), &envelope))

	assert.Equal(t, "success", envelope.Status)
	assert.Equal(t, "validate", envelope.Command)
	assert.Nil(t, envelope.Error)

	dataMap, ok := envelope.Data.(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, true, dataMap["valid"])
	assert.Equal(t, "/tmp/config.yaml", dataMap["config_file"])

	// Both slices must marshal as JSON arrays, never null, so consumers can
	// iterate data.errors / data.warnings without a null check.
	errs, ok := dataMap["errors"].([]interface{})
	require.True(t, ok, "errors must marshal as a JSON array, not null")
	assert.Empty(t, errs)
	warnings, ok := dataMap["warnings"].([]interface{})
	require.True(t, ok, "warnings must marshal as a JSON array, not null")
	assert.Empty(t, warnings)
}

func TestRenderValidationJSON_Failure(t *testing.T) {
	output.SetCommandName("validate")
	defer output.SetCommandName("")

	result := &validator.Result{
		Valid:      false,
		ConfigFile: "/tmp/config.yaml",
		Errors:     []error{errors.New("bad key"), errors.New("bad value")},
		Warnings:   []string{"unknown key: extra"},
	}
	exitErr := validator.ExitCodeForResult(result)
	require.Error(t, exitErr)

	var buf bytes.Buffer
	err := RenderValidationJSON(&buf, result, exitErr)
	require.NoError(t, err, "a rendered failure envelope is not a render error")

	var envelope output.JSONEnvelope
	require.NoError(t, json.Unmarshal(buf.Bytes(), &envelope))

	assert.Equal(t, "error", envelope.Status)
	assert.Equal(t, "validate", envelope.Command)
	require.NotNil(t, envelope.Error)
	assert.Equal(t, exitErr.Error(), envelope.Error.Message)

	require.Nil(t, envelope.Data)
	var failure struct {
		Error struct {
			Details map[string]interface{} `json:"details"`
		} `json:"error"`
	}
	require.NoError(t, json.Unmarshal(buf.Bytes(), &failure))
	dataMap := failure.Error.Details
	require.Equal(t, result.ConfigFile, dataMap["config_file"])
	assert.Equal(t, false, dataMap["valid"])
	assert.Equal(t, []interface{}{"bad key", "bad value"}, dataMap["errors"])
	assert.Equal(t, []interface{}{"unknown key: extra"}, dataMap["warnings"])
}

func TestRenderValidationJSON_WriteError(t *testing.T) {
	result := &validator.Result{Valid: true, ConfigFile: "/tmp/config.yaml"}

	err := RenderValidationJSON(&errorWriter{}, result, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to write JSON output")
}
