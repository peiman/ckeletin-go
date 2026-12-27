// internal/logger/logger_test.go
package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/peiman/ckeletin-go/.ckeletin/pkg/config"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInit(t *testing.T) {
	// Save original viper settings
	originalLogLevel := viper.Get("app.log_level")
	defer func() {
		if originalLogLevel == nil {
			viper.Set("app.log_level", nil)
		} else {
			viper.Set("app.log_level", originalLogLevel)
		}
	}()

	tests := []struct {
		name          string
		logLevel      string
		output        io.Writer
		testMessages  map[string]bool // map of message to whether it should be present
		captureStderr bool
		expectedError bool
	}{
		{
			name:     "Info level",
			logLevel: "info",
			output:   new(bytes.Buffer),
			testMessages: map[string]bool{
				"Info message":  true,
				"Debug message": false,
			},
			expectedError: false,
		},
		{
			name:     "Debug level",
			logLevel: "debug",
			output:   new(bytes.Buffer),
			testMessages: map[string]bool{
				"Info message":  true,
				"Debug message": true,
			},
			expectedError: false,
		},
		{
			name:     "Invalid level defaults to warn",
			logLevel: "invalid",
			output:   new(bytes.Buffer),
			testMessages: map[string]bool{
				"Info message":  false,
				"Debug message": false,
			},
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// SETUP PHASE
			viper.Set("app.log_level", tt.logLevel)
			viper.Set(config.KeyAppLogConsoleLevel, "")

			var buf *bytes.Buffer
			var r, w *os.File
			var capturedOutput *bytes.Buffer

			if tt.output != nil {
				// Use the provided output
				buf, _ = tt.output.(*bytes.Buffer)
				buf.Reset() // Clear buffer for this test
				capturedOutput = buf
			} else if tt.captureStderr {
				// Capture stderr for nil output tests
				capturedOutput = new(bytes.Buffer)

				// Save the original os.Stderr
				oldStderr := os.Stderr

				// Create a pipe to capture os.Stderr
				var err error
				r, w, err = os.Pipe()
				require.NoError(t, err, "Failed to create pipe")

				// Redirect os.Stderr to the write end of the pipe
				os.Stderr = w

				// Setup cleanup to restore stderr
				defer func() {
					// Close the write end of the pipe and restore os.Stderr
					if w != nil {
						w.Close()
					}
					os.Stderr = oldStderr

					// Read the captured output from the read end of the pipe
					if r != nil {
						_, err = io.Copy(capturedOutput, r)
						require.NoError(t, err, "Failed to read from pipe")
						r.Close()
					}
				}()
			}

			// EXECUTION PHASE
			err := Init(tt.output)

			// Log test messages
			for msg := range tt.testMessages {
				if msg == "Debug message" {
					log.Debug().Msg(msg)
				} else {
					log.Info().Msg(msg)
				}
			}

			// For stderr capture, close the write end to flush
			if tt.captureStderr && w != nil {
				w.Close()
				w = nil // prevent double close in defer
			}

			// ASSERTION PHASE
			// Check for expected error
			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			// Check for expected messages in output
			if capturedOutput != nil {
				output := capturedOutput.String()

				for msg, shouldBePresent := range tt.testMessages {
					if shouldBePresent {
						assert.True(t, bytes.Contains([]byte(output), []byte(msg)),
							"Expected message %q in output, but it was not found", msg)
					} else {
						assert.False(t, bytes.Contains([]byte(output), []byte(msg)),
							"Message %q should not be in output, but it was found", msg)
					}
				}
			}
		})
	}
}

func TestSaveAndRestoreLoggerState(t *testing.T) {
	// SETUP PHASE
	// Create a test logger and level
	testBuf := &bytes.Buffer{}
	testLogger := zerolog.New(testBuf).With().Timestamp().Logger()
	testLevel := zerolog.DebugLevel

	// Set the test state
	log.Logger = testLogger
	zerolog.SetGlobalLevel(testLevel)

	// Save the state
	savedLogger, savedLevel := SaveLoggerState()

	// Verify saved state matches what we set
	assert.Equal(t, testLevel, savedLevel,
		"SaveLoggerState() saved level = %v, want %v", savedLevel, testLevel)

	// EXECUTION PHASE
	// Modify the logger and level
	newBuf := &bytes.Buffer{}
	newLogger := zerolog.New(newBuf).With().Str("modified", "true").Logger()
	newLevel := zerolog.WarnLevel

	log.Logger = newLogger
	zerolog.SetGlobalLevel(newLevel)

	// Verify state was changed
	assert.Equal(t, newLevel, zerolog.GlobalLevel(),
		"Failed to modify global level, got %v, want %v", zerolog.GlobalLevel(), newLevel)

	// Restore the original state
	RestoreLoggerState(savedLogger, savedLevel)

	// ASSERTION PHASE
	// Verify the logger and level were restored
	assert.Equal(t, testLevel, zerolog.GlobalLevel(),
		"RestoreLoggerState() level = %v, want %v", zerolog.GlobalLevel(), testLevel)

	assert.Nil(t, logFile, "RestoreLoggerState should close the audit file")

	// Test that the logger is writing to the original buffer
	log.Info().Msg("test message")
	assert.True(t, bytes.Contains(testBuf.Bytes(), []byte("test message")),
		"Restored logger is not writing to original buffer")
	assert.False(t, bytes.Contains(newBuf.Bytes(), []byte("test message")),
		"Restored logger is still writing to new buffer")
}

func TestInitWithFileLogging(t *testing.T) {
	// Create temp directory for log files
	tempDir := t.TempDir()
	logFile := tempDir + "/test.log"

	tests := []struct {
		name          string
		fileEnabled   bool
		filePath      string
		fileLevel     string
		consoleLevel  string
		colorEnabled  string
		expectFileLog bool
		expectedError bool
	}{
		{
			name:          "File logging disabled",
			fileEnabled:   false,
			filePath:      logFile,
			fileLevel:     "debug",
			consoleLevel:  "info",
			colorEnabled:  "false",
			expectFileLog: false,
			expectedError: false,
		},
		{
			name:          "File logging enabled",
			fileEnabled:   true,
			filePath:      logFile,
			fileLevel:     "debug",
			consoleLevel:  "info",
			colorEnabled:  "false",
			expectFileLog: true,
			expectedError: false,
		},
		{
			name:          "File logging with color auto",
			fileEnabled:   true,
			filePath:      logFile + ".2",
			fileLevel:     "debug",
			consoleLevel:  "info",
			colorEnabled:  "auto",
			expectFileLog: true,
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// SETUP
			viper.Set("app.log.file_enabled", tt.fileEnabled)
			viper.Set("app.log.file_path", tt.filePath)
			viper.Set("app.log.file_level", tt.fileLevel)
			viper.Set("app.log.console_level", tt.consoleLevel)
			viper.Set("app.log.color_enabled", tt.colorEnabled)
			viper.Set("app.log.sampling_enabled", false)

			// Ensure file doesn't exist before test
			os.Remove(tt.filePath)

			consoleBuf := &bytes.Buffer{}

			// EXECUTE
			err := Init(consoleBuf)

			// ASSERT
			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			// Log test messages
			log.Debug().Msg("Debug message")
			log.Info().Msg("Info message")

			// Clean up
			Cleanup()

			// Check console output
			consoleOutput := consoleBuf.String()
			assert.True(t, bytes.Contains([]byte(consoleOutput), []byte("Info message")),
				"Console should contain Info message")
			assert.False(t, bytes.Contains([]byte(consoleOutput), []byte("Debug message")),
				"Console should NOT contain Debug message (console level is info)")

			// Check file output if enabled
			if tt.expectFileLog {
				if _, err := os.Stat(tt.filePath); os.IsNotExist(err) {
					assert.Fail(t, "Expected log file to be created at %s", tt.filePath)
				} else {
					fileContent, err := os.ReadFile(tt.filePath)
					require.NoError(t, err, "Failed to read log file")
					fileOutput := string(fileContent)
					assert.True(t, bytes.Contains(fileContent, []byte("Debug message")),
						"File should contain Debug message, got: %s", fileOutput)
					assert.True(t, bytes.Contains(fileContent, []byte("Info message")),
						"File should contain Info message")
				}
			} else {
				if _, err := os.Stat(tt.filePath); !os.IsNotExist(err) {
					assert.Fail(t, "Log file should not be created when file logging is disabled")
				}
			}
		})
	}
}

// TestInit_JSONModeSilencesConsoleNotFile guards the --output json logging
// contract (CKSPEC-OUT-004): the console writer is fully silenced while the
// file (audit) writer keeps receiving entries at its configured level.
func TestInit_JSONModeSilencesConsoleNotFile(t *testing.T) {
	// SETUP PHASE
	savedLogger, savedLevel := SaveLoggerState()
	defer RestoreLoggerState(savedLogger, savedLevel)

	logFile := filepath.Join(t.TempDir(), "audit.log")

	viper.Set(config.KeyAppLogConsoleLevel, "debug")
	viper.Set(config.KeyAppLogFileEnabled, true)
	viper.Set(config.KeyAppLogFilePath, logFile)
	viper.Set(config.KeyAppLogFileLevel, "debug")
	viper.Set(config.KeyAppLogColorEnabled, "false")
	viper.Set(config.KeyAppLogSamplingEnabled, false)
	defer func() {
		viper.Set(config.KeyAppLogFileEnabled, false)
		viper.Set(config.KeyAppLogConsoleLevel, "info")
	}()

	viper.Set(config.KeyAppOutputFormat, "json")
	defer viper.Set(config.KeyAppOutputFormat, "text")

	consoleBuf := &bytes.Buffer{}

	// EXECUTION PHASE
	require.NoError(t, Init(consoleBuf), "Init() failed")

	log.Debug().Msg("json_mode_debug_entry")
	log.Info().Msg("json_mode_info_entry")
	Cleanup()

	// ASSERTION PHASE
	assert.Empty(t, consoleBuf.String(),
		"console must stay silent in JSON mode, even at debug console level")

	content, err := os.ReadFile(logFile)
	require.NoError(t, err, "audit log file must exist in JSON mode")
	assert.Contains(t, string(content), "json_mode_debug_entry",
		"audit file must receive Debug entries in JSON mode")
	assert.Contains(t, string(content), "json_mode_info_entry",
		"audit file must receive Info entries in JSON mode")
}

// TestInit_FileLoggingEnabledButUnopenable_FailsClosed guards the audit-trail
// contract: when file logging is EXPLICITLY enabled and the log file cannot be
// opened, Init must return an error instead of silently degrading to
// console-only logging. A requested audit trail that cannot exist is an error
// — in JSON mode the old Warn-and-continue path lost the warning too (it fired
// into the pre-init logger before log.Logger was replaced), so the caller got
// exit 0, a success envelope, and zero audit entries.
func TestInit_FileLoggingEnabledButUnopenable_FailsClosed(t *testing.T) {
	tests := []struct {
		name    string
		badPath func(t *testing.T) string
		skip    func(t *testing.T)
	}{
		{
			name: "invalid log destination",
			badPath: func(t *testing.T) string {
				t.Helper()
				return "../invalid.log"
			},
		},
		{
			name: "directory creation fails (path component is a file)",
			badPath: func(t *testing.T) string {
				t.Helper()
				blocker := filepath.Join(t.TempDir(), "blocker")
				require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o600),
					"failed to create blocker file")
				return filepath.Join(blocker, "sub", "audit.log")
			},
		},
		{
			name: "file creation fails (parent directory not writable)",
			badPath: func(t *testing.T) string {
				t.Helper()
				roDir := filepath.Join(t.TempDir(), "readonly")
				require.NoError(t, os.MkdirAll(roDir, 0o500),
					"failed to create read-only directory")
				return filepath.Join(roDir, "audit.log")
			},
			skip: func(t *testing.T) {
				t.Helper()
				if runtime.GOOS == "windows" {
					t.Skip("mode 0500 does not remove the owner's write access on Windows")
				}
				if os.Geteuid() == 0 {
					t.Skip("root bypasses directory write permissions")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// SETUP PHASE
			if tt.skip != nil {
				tt.skip(t)
			}
			savedLogger, savedLevel := SaveLoggerState()
			defer RestoreLoggerState(savedLogger, savedLevel)

			viper.Set(config.KeyAppLogFileEnabled, true)
			viper.Set(config.KeyAppLogFilePath, tt.badPath(t))
			viper.Set(config.KeyAppLogFileLevel, "debug")
			viper.Set(config.KeyAppLogConsoleLevel, "info")
			viper.Set(config.KeyAppLogColorEnabled, "false")
			viper.Set(config.KeyAppLogSamplingEnabled, false)
			defer func() {
				viper.Set(config.KeyAppLogFileEnabled, false)
				viper.Set(config.KeyAppLogFilePath, "")
			}()

			// EXECUTION PHASE
			err := Init(io.Discard)

			// ASSERTION PHASE
			require.Error(t, err,
				"Init must fail closed when explicitly enabled file logging cannot open its file")
			assert.Contains(t, err.Error(), "log file",
				"error must identify the log file as the failure")

			Cleanup()
		})
	}
}

// failingCloser simulates a log file whose Close fails during Cleanup.
type failingCloser struct{}

func (failingCloser) Close() error { return errors.New("simulated close failure") }

// TestCleanup_CloseFailureRespectsJSONMode guards the JSON-mode stderr
// contract (CKSPEC-OUT-004) during Cleanup: a close failure must not leak a
// warning onto stderr in JSON mode, while text mode keeps surfacing it.
func TestCleanup_CloseFailureRespectsJSONMode(t *testing.T) {
	tests := []struct {
		name        string
		outputMode  string
		wantWarning bool
	}{
		{
			name:        "JSON mode keeps stderr silent",
			outputMode:  "json",
			wantWarning: false,
		},
		{
			name:        "text mode surfaces the close failure on stderr",
			outputMode:  "",
			wantWarning: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// SETUP PHASE
			viper.Set(config.KeyAppOutputFormat, tt.outputMode)
			defer viper.Set(config.KeyAppOutputFormat, "text")

			origLogFile := logFile
			defer func() { logFile = origLogFile }()
			logFile = failingCloser{}

			r, w, err := os.Pipe()
			require.NoError(t, err, "failed to create stderr pipe")
			origStderr := os.Stderr
			os.Stderr = w

			// EXECUTION PHASE
			Cleanup()

			// ASSERTION PHASE
			os.Stderr = origStderr
			require.NoError(t, w.Close(), "failed to close stderr pipe writer")
			captured, err := io.ReadAll(r)
			require.NoError(t, err, "failed to read captured stderr")

			assert.Nil(t, logFile, "Cleanup must release the log file handle even when Close fails")
			if tt.wantWarning {
				assert.Contains(t, string(captured), "failed to close log file",
					"text mode must surface the close failure on stderr")
			} else {
				assert.Empty(t, string(captured),
					"JSON mode must keep stderr silent even when log file close fails")
			}
		})
	}
}

// TestRuntimeLevelAdjustment tests that changing log levels at runtime actually affects filtering
// This test will initially FAIL - runtime level changes don't affect actual log output
func TestRuntimeLevelAdjustment(t *testing.T) {
	// SETUP PHASE
	savedLogger, savedLevel := SaveLoggerState()
	defer RestoreLoggerState(savedLogger, savedLevel)

	// Initialize logger with INFO level
	buf := &bytes.Buffer{}
	viper.Set("app.log.console_level", "info")
	viper.Set("app.log.file_enabled", false)
	viper.Set("app.log.sampling_enabled", false)

	err := Init(buf)
	require.NoError(t, err, "Init failed")

	// Test 1: Debug messages filtered at INFO level
	buf.Reset()
	log.Debug().Msg("debug_before_change")
	log.Info().Msg("info_before_change")

	output := buf.String()
	assert.False(t, strings.Contains(output, "debug_before_change"),
		"Debug message should be filtered at INFO level")
	assert.True(t, strings.Contains(output, "info_before_change"),
		"Info message should appear at INFO level")

	// Test 2: Change level to DEBUG
	buf.Reset()
	SetConsoleLevel(zerolog.DebugLevel)

	// Test 3: Debug messages now appear
	buf.Reset()
	log.Debug().Msg("debug_after_change")
	log.Info().Msg("info_after_change")

	output = buf.String()
	assert.True(t, strings.Contains(output, "debug_after_change"),
		"Debug message should appear after SetConsoleLevel(DEBUG)")
	assert.True(t, strings.Contains(output, "info_after_change"),
		"Info message should still appear after level change")

	// Test 4: Getter reflects new level
	assert.Equal(t, zerolog.DebugLevel, GetConsoleLevel(),
		"GetConsoleLevel() = %v, want %v", GetConsoleLevel(), zerolog.DebugLevel)

	// Test 5: Change back to WARN
	buf.Reset()
	SetConsoleLevel(zerolog.WarnLevel)

	buf.Reset()
	log.Info().Msg("info_at_warn")
	log.Warn().Msg("warn_at_warn")

	output = buf.String()
	assert.False(t, strings.Contains(output, "info_at_warn"),
		"Info message should be filtered at WARN level")
	assert.True(t, strings.Contains(output, "warn_at_warn"),
		"Warn message should appear at WARN level")
}

// TestRuntimeFileLevelAdjustment tests runtime adjustment for file logging
// This test will initially FAIL - runtime level changes don't affect file output
func TestRuntimeFileLevelAdjustment(t *testing.T) {
	// SETUP PHASE
	savedLogger, savedLevel := SaveLoggerState()
	defer RestoreLoggerState(savedLogger, savedLevel)

	tempDir := t.TempDir()
	logFile := filepath.Join(tempDir, "test.log")

	viper.Set("app.log.console_level", "error") // Console at ERROR
	viper.Set("app.log.file_enabled", true)
	viper.Set("app.log.file_path", logFile)
	viper.Set("app.log.file_level", "info") // File at INFO
	viper.Set("app.log.sampling_enabled", false)
	viper.Set("app.log.color_enabled", "false")

	consoleBuf := &bytes.Buffer{}
	err := Init(consoleBuf)
	require.NoError(t, err, "Init failed")
	defer Cleanup()

	// Debug filtered in both initially
	log.Debug().Msg("debug_initial")

	// Adjust file level to DEBUG
	SetFileLevel(zerolog.DebugLevel)

	log.Debug().Msg("debug_after_file_change")

	Cleanup() // Ensure file is flushed

	fileContent, err := os.ReadFile(logFile)
	require.NoError(t, err, "Failed to read log file")
	output := string(fileContent)

	assert.False(t, strings.Contains(output, "debug_initial"),
		"Initial debug should be filtered")
	assert.True(t, strings.Contains(output, "debug_after_file_change"),
		"Debug should appear in file after SetFileLevel(DEBUG)")

	// Verify console still filters (at ERROR level)
	assert.False(t, strings.Contains(consoleBuf.String(), "debug"),
		"Console should still filter debug messages")
}

func TestLogSampling(t *testing.T) {
	// Create temp directory for log files
	tempDir := t.TempDir()
	logFile := tempDir + "/test-sampling.log"

	// SETUP
	viper.Set("app.log.file_enabled", true)
	viper.Set("app.log.file_path", logFile)
	viper.Set("app.log.file_level", "debug")
	viper.Set("app.log.console_level", "info")
	viper.Set("app.log.color_enabled", "false")
	viper.Set("app.log.sampling_enabled", true)
	viper.Set("app.log.sampling_initial", 2)
	viper.Set("app.log.sampling_thereafter", 10)

	consoleBuf := &bytes.Buffer{}

	// EXECUTE
	err := Init(consoleBuf)
	require.NoError(t, err, "Init() failed")

	// Log many messages - with sampling enabled, not all should appear
	for i := 0; i < 20; i++ {
		log.Debug().Int("iteration", i).Msg("Sampled message")
	}

	// CLEANUP
	Cleanup()

	// ASSERT
	// We can't assert exact counts due to sampling behavior,
	// but we can verify the file was created and contains some logs
	_, err = os.Stat(logFile)
	assert.False(t, os.IsNotExist(err), "Expected log file to be created")
}

func TestClampSamplingValue(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  uint32
	}{
		{name: "Negative clamps to one", input: -5, want: 1},
		{name: "Zero clamps to one", input: 0, want: 1},
		{name: "One passes through", input: 1, want: 1},
		{name: "Typical value passes through", input: 100, want: 100},
		{name: "Max uint32 passes through", input: math.MaxUint32, want: math.MaxUint32},
		{name: "Above max uint32 clamps to max", input: math.MaxUint32 + 1, want: math.MaxUint32},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// EXECUTION PHASE
			got := clampSamplingValue(tt.input)

			// ASSERTION PHASE
			assert.Equal(t, tt.want, got,
				"clampSamplingValue(%d) = %d, want %d", tt.input, got, tt.want)
		})
	}
}

// TestLogSamplingClampsInvalidValues verifies that out-of-range sampling
// config values are clamped to a safe minimum instead of wrapping around in
// the uint32 conversion, which would silently drop log messages.
func TestLogSamplingClampsInvalidValues(t *testing.T) {
	tests := []struct {
		name       string
		initial    int
		thereafter int
	}{
		{name: "Zero values", initial: 0, thereafter: 0},
		{name: "Zero initial with negative thereafter", initial: 0, thereafter: -1},
		{name: "Negative values", initial: -5, thereafter: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// SETUP PHASE
			savedLogger, savedLevel := SaveLoggerState()
			defer RestoreLoggerState(savedLogger, savedLevel)

			viper.Set(config.KeyAppLogConsoleLevel, "info")
			viper.Set(config.KeyAppLogFileEnabled, false)
			viper.Set(config.KeyAppLogColorEnabled, "false")
			viper.Set(config.KeyAppLogSamplingEnabled, true)
			viper.Set(config.KeyAppLogSamplingInitial, tt.initial)
			viper.Set(config.KeyAppLogSamplingThereafter, tt.thereafter)
			defer func() {
				viper.Set(config.KeyAppLogSamplingEnabled, false)
				viper.Set(config.KeyAppLogSamplingInitial, 100)
				viper.Set(config.KeyAppLogSamplingThereafter, 100)
			}()

			buf := &bytes.Buffer{}

			// EXECUTION PHASE
			err := Init(buf)
			require.NoError(t, err, "Init() failed")

			messages := []string{"sample_one", "sample_two", "sample_three"}
			for _, msg := range messages {
				log.Info().Msg(msg)
			}

			// ASSERTION PHASE
			output := buf.String()
			for _, msg := range messages {
				assert.Contains(t, output, msg,
					"message %q should be logged when sampling values are clamped", msg)
			}
		})
	}
}

// TestInitSamplingStatusUsesConfiguredWriter ensures the "Log sampling
// enabled" status message is emitted through the logger Init just configured,
// not through whatever the previous global logger pointed at.
func TestInitSamplingStatusUsesConfiguredWriter(t *testing.T) {
	// SETUP PHASE
	savedLogger, savedLevel := SaveLoggerState()
	defer RestoreLoggerState(savedLogger, savedLevel)

	// Point the current global logger at a different buffer to prove the
	// status message does not land there.
	previousBuf := &bytes.Buffer{}
	log.Logger = zerolog.New(previousBuf)

	viper.Set(config.KeyAppLogConsoleLevel, "info")
	viper.Set(config.KeyAppLogFileEnabled, false)
	viper.Set(config.KeyAppLogColorEnabled, "false")
	viper.Set(config.KeyAppLogSamplingEnabled, true)
	viper.Set(config.KeyAppLogSamplingInitial, 100)
	viper.Set(config.KeyAppLogSamplingThereafter, 100)
	defer viper.Set(config.KeyAppLogSamplingEnabled, false)

	buf := &bytes.Buffer{}

	// EXECUTION PHASE
	require.NoError(t, Init(buf), "Init() failed")

	// ASSERTION PHASE
	assert.Contains(t, buf.String(), "Log sampling enabled",
		"sampling status should be written to the writer configured by Init")
	assert.NotContains(t, previousBuf.String(), "Log sampling enabled",
		"sampling status should not be written to the previous global logger")
}

// TestSetLevelConcurrency exercises concurrent runtime level changes. Run
// with -race it fails if the status log reads log.Logger outside loggerMu
// while another goroutine rebuilds the logger under the lock.
func TestSetLevelConcurrency(t *testing.T) {
	// SETUP PHASE
	savedLogger, savedLevel := SaveLoggerState()
	defer RestoreLoggerState(savedLogger, savedLevel)

	viper.Set(config.KeyAppLogConsoleLevel, "info")
	viper.Set(config.KeyAppLogFileEnabled, false)
	viper.Set(config.KeyAppLogColorEnabled, "false")
	viper.Set(config.KeyAppLogSamplingEnabled, false)

	require.NoError(t, Init(io.Discard), "Init() failed")

	// EXECUTION PHASE
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				SetConsoleLevel(zerolog.DebugLevel)
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				SetFileLevel(zerolog.InfoLevel)
			}
		}()
	}
	wg.Wait()

	// ASSERTION PHASE
	assert.Equal(t, zerolog.DebugLevel, GetConsoleLevel(),
		"console level should reflect the last SetConsoleLevel call")
	assert.Equal(t, zerolog.InfoLevel, GetFileLevel(),
		"file level should reflect the last SetFileLevel call")
}

func TestCleanup(t *testing.T) {
	// Create temp directory for log files
	tempDir := t.TempDir()
	logFile := tempDir + "/test-cleanup.log"

	// SETUP
	viper.Set("app.log.file_enabled", true)
	viper.Set("app.log.file_path", logFile)
	viper.Set("app.log.file_level", "debug")
	viper.Set("app.log.console_level", "info")
	viper.Set("app.log.color_enabled", "false")
	viper.Set("app.log.sampling_enabled", false)

	consoleBuf := &bytes.Buffer{}

	err := Init(consoleBuf)
	require.NoError(t, err, "Init() failed")

	// Log a message to ensure file is created and written to
	log.Info().Msg("Test message before cleanup")

	// EXECUTE
	Cleanup()

	// ASSERT
	// After cleanup, logFile should be nil (we can't directly test this,
	// but we can verify no panic occurs on second cleanup)
	Cleanup() // Should not panic

	// File should exist and contain the logged message
	_, err = os.Stat(logFile)
	assert.False(t, os.IsNotExist(err), "Log file should exist after cleanup")
}

func TestIsColorEnabled(t *testing.T) {
	tests := []struct {
		name           string
		colorConfig    string
		output         io.Writer
		expectedResult bool
	}{
		{
			name:           "Explicit true",
			colorConfig:    "true",
			output:         &bytes.Buffer{},
			expectedResult: true,
		},
		{
			name:           "Explicit false",
			colorConfig:    "false",
			output:         &bytes.Buffer{},
			expectedResult: false,
		},
		{
			name:           "Auto with buffer (not TTY)",
			colorConfig:    "auto",
			output:         &bytes.Buffer{},
			expectedResult: false,
		},
		{
			name:           "Empty string (auto)",
			colorConfig:    "",
			output:         &bytes.Buffer{},
			expectedResult: false,
		},
		{
			name:           "Invalid value",
			colorConfig:    "invalid",
			output:         &bytes.Buffer{},
			expectedResult: false,
		},
		{
			name:           "Auto with file",
			colorConfig:    "auto",
			output:         os.Stdout,
			expectedResult: false, // CI environment, likely not a TTY
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// SETUP
			originalValue := viper.Get("app.log.color_enabled")
			defer viper.Set("app.log.color_enabled", originalValue)
			viper.Set("app.log.color_enabled", tt.colorConfig)

			// EXECUTE
			result := isColorEnabled(tt.output)

			// ASSERT
			assert.Equal(t, tt.expectedResult, result,
				"isColorEnabled() = %v, want %v", result, tt.expectedResult)
		})
	}
}

func TestGetFileLogLevel(t *testing.T) {
	tests := []struct {
		name          string
		fileLevel     string
		expectedLevel zerolog.Level
	}{
		{
			name:          "File level set to debug",
			fileLevel:     "debug",
			expectedLevel: zerolog.DebugLevel,
		},
		{
			name:          "File level empty",
			fileLevel:     "",
			expectedLevel: zerolog.DebugLevel,
		},
		{
			name:          "File level set to trace",
			fileLevel:     "trace",
			expectedLevel: zerolog.TraceLevel,
		},
		{
			name:          "Invalid file level, defaults to debug",
			fileLevel:     "invalid",
			expectedLevel: zerolog.DebugLevel,
		},
		{
			name:          "File level set to error",
			fileLevel:     "error",
			expectedLevel: zerolog.ErrorLevel,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// SETUP
			viper.Set("app.log.file_level", tt.fileLevel)

			// EXECUTE
			result := getFileLogLevel()

			// ASSERT
			assert.Equal(t, tt.expectedLevel, result,
				"getFileLogLevel() = %v, want %v", result, tt.expectedLevel)
		})
	}
}

func TestOpenLogFileWithRotation(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		expectError bool
	}{
		{
			name:        "Valid path",
			path:        t.TempDir() + "/logs/app.log",
			expectError: false,
		},
		{
			name:        "Path with multiple nested dirs",
			path:        t.TempDir() + "/deep/nested/path/app.log",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// SETUP
			viper.Set("app.log.file_max_size", 100)
			viper.Set("app.log.file_max_backups", 3)
			viper.Set("app.log.file_max_age", 28)
			viper.Set("app.log.file_compress", false)

			// EXECUTE
			writer, err := openLogFileWithRotation(tt.path)

			// ASSERT
			if tt.expectError {
				assert.Error(t, err, "Expected error but got none")
			} else {
				assert.NoError(t, err, "Unexpected error: %v", err)
			}
			if writer != nil {
				writer.Close()
			}

			// Verify directory was created
			if !tt.expectError {
				dir := filepath.Dir(tt.path)
				_, statErr := os.Stat(dir)
				assert.False(t, os.IsNotExist(statErr), "Expected directory %s to be created", dir)
			}
		})
	}
}

// fixedLogTime is the timestamp console and file assertions share.
var fixedLogTime = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func withFixedLogTime(t *testing.T) {
	t.Helper()
	previous := zerolog.TimestampFunc
	zerolog.TimestampFunc = func() time.Time { return fixedLogTime }
	t.Cleanup(func() { zerolog.TimestampFunc = previous })
}

func silenceConsoleTimeNoise(t *testing.T) {
	t.Helper()
	viper.Set(config.KeyAppLogConsoleLevel, "debug")
	viper.Set(config.KeyAppLogLevel, "debug")
	viper.Set(config.KeyAppLogFileEnabled, false)
	viper.Set(config.KeyAppLogSamplingEnabled, false)
	viper.Set(config.KeyAppLogColorEnabled, "false")
	t.Setenv("NO_COLOR", "")
	unsetConsoleTimeEnv(t)
	t.Cleanup(func() {
		viper.Set(config.KeyAppLogConsoleTimeFormat, time.RFC3339)
		viper.Set(config.KeyAppLogColorEnabled, "auto")
		viper.Set(config.KeyAppLogFileEnabled, false)
	})
}

type closeCounter struct {
	n int
}

func (c *closeCounter) Close() error {
	c.n++
	return nil
}

func TestInitClosesPreviousAuditFile(t *testing.T) {
	previous := &closeCounter{}
	logFile = previous
	// TempDir's cleanup runs after this function returns. Close the audit
	// file first, or Windows cannot delete app.log.
	dir := t.TempDir()
	defer Cleanup()
	t.Cleanup(func() {
		viper.Set(config.KeyAppLogFileEnabled, false)
	})
	viper.Set(config.KeyAppLogFileEnabled, true)
	viper.Set(config.KeyAppLogFilePath, filepath.Join(dir, "app.log"))
	viper.Set(config.KeyAppLogFileLevel, "debug")
	viper.Set(config.KeyAppLogColorEnabled, "false")
	viper.Set(config.KeyAppLogSamplingEnabled, false)

	require.NoError(t, Init(&bytes.Buffer{}))
	assert.Equal(t, 1, previous.n)
}

func TestFileLoggingEnabledIsDebug(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	viper.Set(config.KeyAppLogFileEnabled, true)
	viper.Set(config.KeyAppLogFilePath, path)
	viper.Set(config.KeyAppLogFileLevel, "debug")
	viper.Set(config.KeyAppLogColorEnabled, "false")
	viper.Set(config.KeyAppLogSamplingEnabled, false)
	t.Cleanup(func() {
		Cleanup()
		viper.Set(config.KeyAppLogFileEnabled, false)
		viper.Set(config.KeyAppLogConsoleLevel, "")
	})

	for _, level := range []string{"info", "warn"} {
		viper.Set(config.KeyAppLogConsoleLevel, level)
		buf := &bytes.Buffer{}
		require.NoError(t, Init(buf))
		assert.NotContains(t, buf.String(), "File logging enabled", level)
	}

	viper.Set(config.KeyAppLogConsoleLevel, "debug")
	buf := &bytes.Buffer{}
	require.NoError(t, Init(buf))
	assert.Contains(t, buf.String(), "File logging enabled")
	body, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(body), "File logging enabled")
}

func TestConsoleAndFileLevelPrecedence(t *testing.T) {
	viper.Set(config.KeyAppLogFileEnabled, false)
	viper.Set(config.KeyAppLogColorEnabled, "false")
	viper.Set(config.KeyAppLogSamplingEnabled, false)
	t.Cleanup(func() {
		Cleanup()
		viper.Set(config.KeyAppLogLevel, "info")
		viper.Set(config.KeyAppLogConsoleLevel, "")
		viper.Set(config.KeyAppLogFileLevel, "debug")
		viper.Set(config.KeyAppLogFileEnabled, false)
	})

	t.Run("only log_level", func(t *testing.T) {
		viper.Set(config.KeyAppLogConsoleLevel, "")
		viper.Set(config.KeyAppLogLevel, "warn")
		buf := &bytes.Buffer{}
		require.NoError(t, Init(buf))
		log.Info().Msg("info-line")
		log.Warn().Msg("warn-line")
		assert.NotContains(t, buf.String(), "info-line")
		assert.Contains(t, buf.String(), "warn-line")
	})

	t.Run("only console_level", func(t *testing.T) {
		viper.Set(config.KeyAppLogLevel, "")
		viper.Set(config.KeyAppLogConsoleLevel, "info")
		buf := &bytes.Buffer{}
		require.NoError(t, Init(buf))
		log.Info().Msg("console-info")
		assert.Contains(t, buf.String(), "console-info")
	})

	t.Run("both", func(t *testing.T) {
		viper.Set(config.KeyAppLogLevel, "error")
		viper.Set(config.KeyAppLogConsoleLevel, "debug")
		buf := &bytes.Buffer{}
		require.NoError(t, Init(buf))
		log.Debug().Msg("both-debug")
		assert.Contains(t, buf.String(), "both-debug")
	})

	t.Run("neither", func(t *testing.T) {
		viper.Set(config.KeyAppLogLevel, "")
		viper.Set(config.KeyAppLogConsoleLevel, "")
		buf := &bytes.Buffer{}
		require.NoError(t, Init(buf))
		log.Info().Msg("neither-info")
		log.Warn().Msg("neither-warn")
		assert.NotContains(t, buf.String(), "neither-info")
		assert.Contains(t, buf.String(), "neither-warn")
	})

	t.Run("file level ignores log_level", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "app.log")
		viper.Set(config.KeyAppLogLevel, "error")
		viper.Set(config.KeyAppLogConsoleLevel, "error")
		viper.Set(config.KeyAppLogFileLevel, "")
		viper.Set(config.KeyAppLogFileEnabled, true)
		viper.Set(config.KeyAppLogFilePath, path)
		require.NoError(t, Init(&bytes.Buffer{}))
		log.Debug().Msg("file-debug")
		Cleanup()
		body, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Contains(t, string(body), "file-debug")
	})
}

func TestComponentSharesSinkAndDefaultFieldLoses(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	viper.Set(config.KeyAppLogFileEnabled, true)
	viper.Set(config.KeyAppLogFilePath, path)
	viper.Set(config.KeyAppLogFileLevel, "debug")
	viper.Set(config.KeyAppLogConsoleLevel, "debug")
	viper.Set(config.KeyAppLogColorEnabled, "false")
	viper.Set(config.KeyAppLogSamplingEnabled, false)
	t.Cleanup(func() {
		SetDefaultFields(nil)
		Cleanup()
		viper.Set(config.KeyAppLogFileEnabled, false)
		viper.Set(config.KeyAppLogConsoleLevel, "")
	})

	console := &bytes.Buffer{}
	SetDefaultFields(map[string]string{"component": "base", "run": "one"})
	require.NoError(t, Init(console))
	before := Component("engine")
	before.Info().Msg("from-before")
	assert.Contains(t, console.String(), "from-before")
	assert.Contains(t, console.String(), "component=engine")
	assert.Contains(t, console.String(), "run=one")

	SetConsoleLevel(zerolog.ErrorLevel)
	console.Reset()
	before.Info().Msg("hidden-before")
	after := Component("engine")
	after.Info().Msg("hidden-after")
	assert.NotContains(t, console.String(), "hidden-before")
	assert.NotContains(t, console.String(), "hidden-after")

	SetFileLevel(zerolog.ErrorLevel)
	before.Debug().Msg("file-hidden")
	log.Error().Str("component", "event").Msg("override")
	Cleanup()

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 1, "a component logger must not open a second file")

	body, err := os.ReadFile(path)
	require.NoError(t, err)
	seen := map[string]int{}
	for _, line := range strings.Split(string(body), "\n") {
		if line == "" || !strings.Contains(line, "{") {
			continue
		}
		assert.Equal(t, 1, strings.Count(line, `"component"`), line)
		var event map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &event))
		message, _ := event["message"].(string)
		seen[message]++
		switch message {
		case "from-before", "hidden-before", "hidden-after":
			assert.Equal(t, "engine", event["component"], message)
			assert.Equal(t, "one", event["run"], message)
		case "override":
			assert.Equal(t, "event", event["component"])
			assert.Equal(t, "one", event["run"])
		}
	}
	assert.Equal(t, 1, seen["from-before"])
	assert.Equal(t, 1, seen["hidden-before"])
	assert.Equal(t, 1, seen["hidden-after"])
	assert.Equal(t, 0, seen["file-hidden"])
	assert.Equal(t, 1, seen["override"])
}

func consoleLine(t *testing.T, format *string) string {
	t.Helper()
	if format == nil {
		// Leave the key unset so Init takes the historical RFC3339 path.
	} else {
		viper.Set(config.KeyAppLogConsoleTimeFormat, *format)
	}
	buf := &bytes.Buffer{}
	require.NoError(t, Init(buf))
	t.Cleanup(func() { Cleanup() })
	log.Warn().Msg("hello")
	return buf.String()
}

func TestConsoleTimeFormat_UnsetMatchesRFC3339(t *testing.T) {
	savedLogger, savedLevel := SaveLoggerState()
	t.Cleanup(func() { RestoreLoggerState(savedLogger, savedLevel) })
	withFixedLogTime(t)
	silenceConsoleTimeNoise(t)

	unset := consoleLine(t, nil)
	explicit := time.RFC3339
	again := consoleLine(t, &explicit)

	want := fixedLogTime.In(time.Local).Format(time.RFC3339) + " WRN hello\n"
	assert.Equal(t, want, unset, "unset key must stay byte-identical to the historical RFC3339 console line")
	assert.Equal(t, unset, again, "an explicit RFC3339 layout must match the unset default")
}

func unsetConsoleTimeEnv(t *testing.T) {
	t.Helper()
	const suffix = "APP_LOG_CONSOLE_TIME_FORMAT"
	for _, entry := range os.Environ() {
		key, _, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if key == suffix || strings.HasSuffix(key, "_"+suffix) {
			t.Setenv(key, "ckeletin-unset")
			os.Unsetenv(key)
		}
	}
}

func TestComponentBeforeInitSharesSinks(t *testing.T) {
	savedLogger, savedLevel := SaveLoggerState()
	t.Cleanup(func() { RestoreLoggerState(savedLogger, savedLevel) })
	// An earlier test's Init must not make this pass. The logger starts
	// unready, on stderr, the way a single -run sees the process.
	loggerReady = false
	log.Logger = zerolog.New(os.Stderr).With().Timestamp().Logger()

	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	viper.Set(config.KeyAppLogFileEnabled, true)
	viper.Set(config.KeyAppLogFilePath, path)
	viper.Set(config.KeyAppLogFileLevel, "debug")
	viper.Set(config.KeyAppLogConsoleLevel, "warn")
	viper.Set(config.KeyAppLogColorEnabled, "false")
	viper.Set(config.KeyAppLogSamplingEnabled, false)
	t.Cleanup(func() {
		viper.Set(config.KeyAppLogFileEnabled, false)
		viper.Set(config.KeyAppLogConsoleLevel, "")
	})

	early := Component("early")
	console := &bytes.Buffer{}
	require.NoError(t, Init(console))
	early.Warn().Msg("after-init")
	Cleanup()

	assert.Contains(t, console.String(), "after-init")
	assert.Contains(t, console.String(), "component=early")
	body, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(body), "after-init")
	assert.Contains(t, string(body), "early")
}

func TestRebuildLoggerKeepsShadowLinesOffTheConsole(t *testing.T) {
	savedLogger, savedLevel := SaveLoggerState()
	t.Cleanup(func() { RestoreLoggerState(savedLogger, savedLevel) })
	viper.Set(config.KeyAppLogFileEnabled, false)
	viper.Set(config.KeyAppLogConsoleLevel, "debug")
	viper.Set(config.KeyAppLogColorEnabled, "false")
	viper.Set(config.KeyAppLogSamplingEnabled, false)
	t.Cleanup(func() { viper.Set(config.KeyAppLogConsoleLevel, "") })

	buf := &bytes.Buffer{}
	require.NoError(t, Init(buf))
	log.Debug().Msg(UserOutputMessage)
	SetConsoleLevel(zerolog.DebugLevel)
	log.Debug().Msg(UserOutputMessage)
	assert.NotContains(t, buf.String(), UserOutputMessage)
}

func TestConsoleTimeFormat_EmptyEnvClearsTimestamp(t *testing.T) {
	savedLogger, savedLevel := SaveLoggerState()
	t.Cleanup(func() { RestoreLoggerState(savedLogger, savedLevel) })
	withFixedLogTime(t)
	silenceConsoleTimeNoise(t)

	viper.Set(config.KeyAppLogConsoleTimeFormat, "15:04:05")
	SetEnvPrefix("CKELETIN")
	t.Cleanup(func() { SetEnvPrefix("") })
	t.Setenv("OTHER_APP_LOG_CONSOLE_TIME_FORMAT", "15:04:05")
	t.Setenv("CKELETIN_APP_LOG_CONSOLE_TIME_FORMAT", "")
	buf := &bytes.Buffer{}
	require.NoError(t, Init(buf))
	t.Cleanup(func() { Cleanup() })
	log.Warn().Msg("hello")
	assert.Equal(t, "WRN hello\n", buf.String())
}

func TestConsoleTimeFormat_EmptyDropsTimestamp(t *testing.T) {
	savedLogger, savedLevel := SaveLoggerState()
	t.Cleanup(func() { RestoreLoggerState(savedLogger, savedLevel) })
	withFixedLogTime(t)
	silenceConsoleTimeNoise(t)

	empty := ""
	got := consoleLine(t, &empty)
	assert.Equal(t, "WRN hello\n", got)
	assert.True(t, strings.HasPrefix(got, "WRN "), "console line starts with the level token")
}

func TestConsoleTimeFormat_CustomLayout(t *testing.T) {
	savedLogger, savedLevel := SaveLoggerState()
	t.Cleanup(func() { RestoreLoggerState(savedLogger, savedLevel) })
	withFixedLogTime(t)
	silenceConsoleTimeNoise(t)

	layout := "15:04:05"
	got := consoleLine(t, &layout)
	want := fixedLogTime.In(time.Local).Format(layout) + " WRN hello\n"
	assert.Equal(t, want, got)
}

func TestConsoleTimeFormat_FileKeepsTimestamp(t *testing.T) {
	savedLogger, savedLevel := SaveLoggerState()
	t.Cleanup(func() { RestoreLoggerState(savedLogger, savedLevel) })
	withFixedLogTime(t)
	silenceConsoleTimeNoise(t)

	logFile := filepath.Join(t.TempDir(), "audit.log")
	viper.Set(config.KeyAppLogFileEnabled, true)
	viper.Set(config.KeyAppLogFilePath, logFile)
	viper.Set(config.KeyAppLogFileLevel, "debug")
	empty := ""
	_ = consoleLine(t, &empty)

	content, err := os.ReadFile(logFile)
	require.NoError(t, err)
	assert.Contains(t, string(content), "hello")
	assert.Contains(t, string(content), fixedLogTime.Format(time.RFC3339),
		"audit file keeps a full timestamp when the console timestamp is omitted")
}

func TestConsoleTimeFormat_RebuildKeepsFormat(t *testing.T) {
	savedLogger, savedLevel := SaveLoggerState()
	t.Cleanup(func() { RestoreLoggerState(savedLogger, savedLevel) })
	withFixedLogTime(t)
	silenceConsoleTimeNoise(t)

	layout := "15:04:05"
	viper.Set(config.KeyAppLogConsoleTimeFormat, layout)
	buf := &bytes.Buffer{}
	require.NoError(t, Init(buf))
	t.Cleanup(func() { Cleanup() })
	log.Warn().Msg("before")

	viper.Set(config.KeyAppLogConsoleTimeFormat, time.RFC3339)
	SetConsoleLevel(zerolog.DebugLevel)
	log.Warn().Msg("after")

	short := fixedLogTime.In(time.Local).Format(layout)
	assert.Contains(t, buf.String(), short+" WRN before")
	assert.Contains(t, buf.String(), short+" WRN after")
	assert.NotContains(t, buf.String(), "2026")
}

func TestConsoleTimeFormat_ColorUnchanged(t *testing.T) {
	savedLogger, savedLevel := SaveLoggerState()
	t.Cleanup(func() { RestoreLoggerState(savedLogger, savedLevel) })
	withFixedLogTime(t)
	silenceConsoleTimeNoise(t)
	layout := "15:04:05"

	viper.Set(config.KeyAppLogColorEnabled, "false")
	viper.Set(config.KeyAppLogConsoleTimeFormat, layout)
	plain := &bytes.Buffer{}
	require.NoError(t, Init(plain))
	log.Warn().Msg("plain")
	Cleanup()

	viper.Set(config.KeyAppLogColorEnabled, "true")
	colored := &bytes.Buffer{}
	require.NoError(t, Init(colored))
	t.Cleanup(func() { Cleanup() })
	log.Warn().Msg("colored")

	assert.NotContains(t, plain.String(), "\x1b[")
	assert.Contains(t, colored.String(), "\x1b[")
	assert.Contains(t, colored.String(), "WRN")
}
