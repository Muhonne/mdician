// Package editor selects the external terminal editor used by the TUI escape
// hatch.
package editor

import (
	"os/exec"
	"strings"
)

const fallbackEditor = "vi"

// Command describes the external editor invocation selected for a workspace.
type Command struct {
	Name string
	Args []string
}

// Select chooses the editor command from an environment snapshot.
func Select(environ []string) Command {
	value := lookup(environ, "EDITOR")
	if strings.TrimSpace(value) == "" {
		return Command{Name: fallbackEditor}
	}
	return Parse(value)
}

// Parse converts an editor command line into a command name and arguments.
func Parse(value string) Command {
	fields := splitFields(value)
	if len(fields) == 0 {
		return Command{Name: fallbackEditor}
	}
	return Command{
		Name: fields[0],
		Args: append([]string(nil), fields[1:]...),
	}
}

// Process builds an executable command for the selected editor and file.
func (c Command) Process(path string) *exec.Cmd {
	if strings.TrimSpace(c.Name) == "" {
		c.Name = fallbackEditor
	}
	args := append([]string(nil), c.Args...)
	args = append(args, path)
	return exec.Command(c.Name, args...)
}

func lookup(environ []string, key string) string {
	prefix := key + "="
	for _, entry := range environ {
		if strings.HasPrefix(entry, prefix) {
			return strings.TrimPrefix(entry, prefix)
		}
	}
	return ""
}

func splitFields(value string) []string {
	var fields []string
	var builder strings.Builder
	var quote rune
	escaped := false

	flush := func() {
		if builder.Len() == 0 {
			return
		}
		fields = append(fields, builder.String())
		builder.Reset()
	}

	for _, char := range value {
		switch {
		case escaped:
			builder.WriteRune(char)
			escaped = false
		case char == '\\':
			escaped = true
		case quote != 0:
			if char == quote {
				quote = 0
			} else {
				builder.WriteRune(char)
			}
		case char == '\'' || char == '"':
			quote = char
		case char == ' ' || char == '\t' || char == '\n' || char == '\r':
			flush()
		default:
			builder.WriteRune(char)
		}
	}
	if escaped {
		builder.WriteRune('\\')
	}
	flush()
	return fields
}
