// Command command-markers classifies files selected by validate-command-patterns.sh.
// Read paths from stdin so even a *.go path is data, never a go run source file.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"go/scanner"
	"go/token"
	"io"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"unicode"
)

var marker = regexp.MustCompile(`^// ckeletin:allow-custom-command($|[ \t:—–]|- )`)

// Recognize common headers without rejecting a reason such as "Copyright
// command emits completion scripts". Relevance still needs review.
var header = regexp.MustCompile(`(?i)^(` +
	`(\./)?cmd/.*\.go$|go:|\+build\b|line .*:[0-9]+$|Code generated .* DO NOT EDIT\.|` +
	`SPDX-|Licensed under\b|License:|©|Copyright\s*(\(c\)|©|[0-9]{4}\b))`)

func hasReason(text string) bool {
	text = strings.TrimLeftFunc(text, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune("-—:–", r) })
	return strings.IndexFunc(text, unicode.IsLetter) >= 0 && !header.MatchString(text)
}

func classify(name string, src []byte) (string, error) {
	file := token.NewFileSet().AddFile(name, -1, len(src))
	var scan scanner.Scanner
	scan.Init(file, src, nil, scanner.ScanComments)
	status := "check"
	var needReason []int
	reasons := make(map[int]bool)
	for {
		pos, tok, text := scan.Scan()
		if tok == token.EOF {
			break
		}
		if tok != token.COMMENT || !strings.HasPrefix(text, "//") {
			continue
		}
		// Use physical lines even when a line directive remaps the location.
		line := file.PositionFor(pos, false).Line
		if prefix := marker.FindString(text); prefix != "" {
			status = "exempt"
			if !hasReason(text[len(prefix):]) {
				needReason = append(needReason, line)
			}
			continue
		}
		start := file.Offset(file.LineStart(line))
		if len(bytes.TrimSpace(src[start:file.Offset(pos)])) == 0 {
			reasons[line] = hasReason(text[2:])
		}
	}
	if scan.ErrorCount != 0 {
		return "", fmt.Errorf("cannot scan command comments in %s", name)
	}
	for _, line := range needReason {
		if !reasons[line-1] && !reasons[line+1] {
			return "bare", nil
		}
	}
	return status, nil
}

func run(files fs.FS, in io.Reader, out io.Writer) error {
	paths := bufio.NewScanner(in)
	for paths.Scan() {
		path := paths.Text()
		src, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		status, err := classify(path, src)
		if err != nil {
			return err
		}
		if _, err = fmt.Fprintf(out, "%s\t%s\n", status, path); err != nil {
			return err
		}
	}
	return paths.Err()
}

func main() {
	if err := run(os.DirFS("."), os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
