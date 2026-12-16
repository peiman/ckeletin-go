// internal/docs/generator.go

package docs

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/peiman/ckeletin-go/.ckeletin/pkg/config"
	"github.com/peiman/ckeletin-go/internal/projectdefaults"
	"github.com/rs/zerolog/log"
)

// projectDefaultsTOML is the overlay the convenience generators publish.
// Production is the embedded project file. Tests replace the slice.
var projectDefaultsTOML = projectdefaults.TOML

// Generator handles document generation based on configuration
type Generator struct {
	cfg     Config
	appInfo AppInfo
}

// errWriter wraps an io.Writer and captures the first write error so long
// sequences of writes can be checked once at the end. After a write fails,
// subsequent printf calls are no-ops.
type errWriter struct {
	w   io.Writer
	err error
}

func (ew *errWriter) printf(format string, args ...any) {
	if ew.err != nil {
		return
	}
	_, ew.err = fmt.Fprintf(ew.w, format, args...)
}

// NewGenerator creates a new document generator with the given configuration
func NewGenerator(cfg Config) *Generator {
	return &Generator{
		cfg:     cfg,
		appInfo: AppInfo{}, // Empty AppInfo, will be populated when needed
	}
}

// SetAppInfo sets the application information used for documentation
func (g *Generator) SetAppInfo(info AppInfo) {
	g.appInfo = info
}

// Generate produces documentation in the configured format
func (g *Generator) Generate() error {
	audit := newDocumentAudit()
	if err := g.generate(g.cfg.Writer, audit); err != nil {
		return err
	}
	audit.delivered(g.cfg)
	return nil
}

func (g *Generator) generate(writer io.Writer, audit *documentAudit) error {
	var file io.WriteCloser

	// If output file is specified, create it
	if g.cfg.OutputFile != "" {
		var err error
		file, err = openOutputFile(g.cfg.OutputFile)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}
		// Defer close only for cleanup (in case of panic or early return)
		// We'll explicitly close below to check the error
		defer func() {
			// Only close if we haven't already closed explicitly
			if file != nil {
				_ = file.Close()
			}
		}()
		writer = file
		log.Debug().Str("component", "docs").Str("file", g.cfg.OutputFile).Msg("Writing documentation to file")
	}

	writer = io.MultiWriter(writer, audit)
	var err error
	switch strings.ToLower(g.cfg.OutputFormat) {
	case FormatMarkdown:
		err = g.GenerateMarkdownDocs(writer, g.appInfo)
	case FormatYAML:
		err = g.GenerateYAMLDocs(writer)
	default:
		err = fmt.Errorf("unsupported format: %s", g.cfg.OutputFormat)
	}

	// If we opened a file, close it explicitly and check for errors
	if file != nil {
		closeErr := file.Close()
		file = nil // Mark as closed so defer doesn't try again

		if closeErr != nil {
			log.Debug().Err(closeErr).Str("component", "docs").Str("file", g.cfg.OutputFile).Msg("Failed to close output file")
			// Handle both generation and close errors
			if err != nil {
				// Both errors occurred - join them properly using errors.Join
				log.Warn().Err(closeErr).Str("component", "docs").Msg("File close also failed after generation error")
				return errors.Join(fmt.Errorf("generation failed: %w", err), fmt.Errorf("file close failed: %w", closeErr))
			}
			// Only close error - generation succeeded
			return fmt.Errorf("failed to close output file: %w", closeErr)
		}
	}

	// Return generation error (if any)
	return err
}

// GenerateMarkdown is a convenience function to generate markdown documentation directly
func GenerateMarkdown(writer io.Writer, appInfo AppInfo) error {
	registry, err := registryWithProjectDefaults()
	if err != nil {
		return err
	}
	g := NewGenerator(Config{
		Writer:       writer,
		OutputFormat: FormatMarkdown,
		OutputFile:   "",
		Registry:     registry,
	})
	g.SetAppInfo(appInfo)
	return g.GenerateMarkdownDocs(writer, appInfo)
}

// GenerateYAML is a convenience function to generate YAML configuration template directly
func GenerateYAML(writer io.Writer) error {
	registry, err := registryWithProjectDefaults()
	if err != nil {
		return err
	}
	g := NewGenerator(Config{
		Writer:       writer,
		OutputFormat: FormatYAML,
		OutputFile:   "",
		Registry:     registry,
	})
	return g.GenerateYAMLDocs(writer)
}

func registryWithProjectDefaults() (RegistryFunc, error) {
	opts, err := config.EffectiveRegistry(projectDefaultsTOML)
	if err != nil {
		return nil, err
	}
	return func() []config.ConfigOption { return opts }, nil
}
