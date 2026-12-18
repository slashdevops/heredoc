// Command error-messages shows heredoc.Docf writing multi-line, actionable
// error messages that stay readable in the source, inside an error type that
// keeps errors.Is and errors.As working.
//
//	go run ./examples/error-messages
package main

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/slashdevops/heredoc"
)

// ConfigError explains a configuration problem and how to fix it.
type ConfigError struct {
	Path string
	Err  error
}

func (e *ConfigError) Error() string {
	// Docf dedents first and formats second, so a wrapped error whose text
	// holds newlines or leading spaces is inserted as it is.
	return heredoc.Docf(`
		cannot load configuration %q: %v

		To fix it:
		  1. create the file:      touch %[1]q
		  2. or point to another:  APP_CONFIG=/path/to/config.yaml
		  3. or run with defaults: app --no-config
	`, e.Path, e.Err)
}

func (e *ConfigError) Unwrap() error { return e.Err }

func loadConfig(path string) error {
	return &ConfigError{Path: path, Err: fs.ErrNotExist}
}

func main() {
	err := loadConfig("/etc/app/config.yaml")
	fmt.Print(err)

	// The message is text; the error is still an error.
	fmt.Println("not exist:", errors.Is(err, fs.ErrNotExist))

	var ce *ConfigError
	fmt.Println("config error:", errors.As(err, &ce), ce.Path)
}
