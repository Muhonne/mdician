package editor

import "testing"

func TestSelectUsesEditorEnvironment(t *testing.T) {
	command := Select([]string{"SHELL=/bin/zsh", "EDITOR=nvim --clean"})

	if command.Name != "nvim" {
		t.Fatalf("Name = %q, want nvim", command.Name)
	}
	if len(command.Args) != 1 || command.Args[0] != "--clean" {
		t.Fatalf("Args = %#v, want --clean", command.Args)
	}
}

func TestSelectHandlesQuotedEditorCommand(t *testing.T) {
	command := Select([]string{`EDITOR="/Applications/Visual Studio Code.app/Contents/Resources/app/bin/code" --wait`})

	if command.Name != "/Applications/Visual Studio Code.app/Contents/Resources/app/bin/code" {
		t.Fatalf("Name = %q, want quoted app path", command.Name)
	}
	if len(command.Args) != 1 || command.Args[0] != "--wait" {
		t.Fatalf("Args = %#v, want --wait", command.Args)
	}
}

func TestSelectHandlesQuotedArguments(t *testing.T) {
	command := Select([]string{`EDITOR=vim +"set ft=markdown"`})

	if command.Name != "vim" {
		t.Fatalf("Name = %q, want vim", command.Name)
	}
	if len(command.Args) != 1 || command.Args[0] != "+set ft=markdown" {
		t.Fatalf("Args = %#v, want quoted argument", command.Args)
	}
}

func TestSelectUsesFallbackWhenEditorUnset(t *testing.T) {
	command := Select([]string{"SHELL=/bin/zsh"})

	if command.Name != fallbackEditor {
		t.Fatalf("Name = %q, want %q", command.Name, fallbackEditor)
	}
	if len(command.Args) != 0 {
		t.Fatalf("Args = %#v, want none", command.Args)
	}
}

func TestSelectUsesFallbackWhenEditorBlank(t *testing.T) {
	command := Select([]string{"EDITOR=   "})

	if command.Name != fallbackEditor {
		t.Fatalf("Name = %q, want %q", command.Name, fallbackEditor)
	}
}

func TestCommandProcessAppendsPath(t *testing.T) {
	command := Command{Name: "vim", Args: []string{"-n"}}

	process := command.Process("/tmp/doc.md")

	want := []string{"vim", "-n", "/tmp/doc.md"}
	if len(process.Args) != len(want) {
		t.Fatalf("Args = %#v, want %#v", process.Args, want)
	}
	for i := range want {
		if process.Args[i] != want[i] {
			t.Fatalf("Args[%d] = %q, want %q", i, process.Args[i], want[i])
		}
	}
}
