package ui

import (
	"fmt"
	"io"

	"github.com/charmbracelet/lipgloss"
	"github.com/peiman/ckeletin-go/.ckeletin/pkg/render"
	"github.com/rs/zerolog/log"
)

// RenderSuccess prints a success message to the writer (stdout) and shadows it to the log file.
//
// Stream 1 (Data): Prints formatted message to out
// Stream 3 (Audit): Logs raw data to file
func RenderSuccess(out io.Writer, message string, data interface{}) error {
	if render.IsJSONMode() {
		data = render.ResolveJSONData(data)
		if err := render.RenderJSON(out, render.JSONEnvelope{
			Status:  "success",
			Command: render.CommandName(),
			Data:    data,
		}); err != nil {
			return err
		}
	} else {
		style := lipgloss.NewStyle().Foreground(lipgloss.Color("42")).Bold(true)
		if _, err := fmt.Fprintf(out, "%s %s\n", style.Render("✔"), message); err != nil {
			return err
		}
		if str, ok := data.(string); ok && str != "" && str != message {
			if _, err := fmt.Fprintln(out, str); err != nil {
				return err
			}
		}
	}

	// Only claim success after the final write, using the payload actually rendered.
	event := log.Debug().Str("command", render.CommandName()).Str("user_message", message)
	if data != nil {
		event.Interface("data", data)
	}
	event.Msg("Command executed successfully")
	return nil
}

// RenderError prints an error message to the writer (stderr usually) and logs the full error.
//
// Stream 2 (Status): Prints friendly error to out
// Stream 3 (Audit): Logs full error with stack trace to file
func RenderError(out io.Writer, friendlyMessage string, err error) error {
	if render.IsJSONMode() {
		if writeErr := render.RenderJSON(out, render.JSONEnvelope{
			Status: "error", Command: render.CommandName(), Error: &render.JSONError{Message: friendlyMessage},
		}); writeErr != nil {
			return writeErr
		}
	} else {
		style := lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
		if _, writeErr := fmt.Fprintf(out, "%s %s\n", style.Render("✘ Error:"), friendlyMessage); writeErr != nil {
			return writeErr
		}
	}
	log.Debug().Str("command", render.CommandName()).Err(err).Str("user_error", friendlyMessage).Msg("Command failed")
	return nil
}
