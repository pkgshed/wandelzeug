// Package prompts asks the questions of "wlz new" on the terminal with
// charmbracelet/huh. This is the only package that imports huh. A
// cancelled question, such as one ended with Ctrl+C, returns ErrCancelled,
// so nothing gets recorded.
package prompts

import (
	"errors"
	"os"

	"github.com/charmbracelet/huh"

	"github.com/pkgshed/wandelzeug/internal/terminal"
)

// ErrCancelled reports a question that the user cancelled.
var ErrCancelled = errors.New("new: cancelled, nothing recorded")

// Terminal asks questions on the terminal of the process.
type Terminal struct{}

// Interactive reports whether stdin is a terminal to ask questions on.
func (Terminal) Interactive() bool {
	return terminal.IsTerminal(os.Stdin)
}

// answered turns huh's error for an aborted question into ErrCancelled.
func answered(err error) error {
	if errors.Is(err, huh.ErrUserAborted) {
		return ErrCancelled
	}
	return err
}

// Text asks for one line of text.
func (Terminal) Text(message, placeholder string, validate func(string) error) (string, error) {
	var answer string
	input := huh.NewInput().Title(message).Placeholder(placeholder).Validate(validate).Value(&answer)
	return answer, answered(input.Run())
}

// Lines asks for several lines of text.
func (Terminal) Lines(message string, validate func(string) error) (string, error) {
	var answer string
	text := huh.NewText().Title(message).Validate(validate).Value(&answer)
	return answer, answered(text.Run())
}

func options(labels []string) []huh.Option[int] {
	choices := make([]huh.Option[int], len(labels))
	for index, label := range labels {
		choices[index] = huh.NewOption(label, index)
	}
	return choices
}

// Choice asks for one of the labels and returns its index.
func (Terminal) Choice(message string, labels []string) (int, error) {
	var index int
	selection := huh.NewSelect[int]().Title(message).Options(options(labels)...).Value(&index)
	return index, answered(selection.Run())
}

// errNoChoice keeps a required question open until one choice is made.
var errNoChoice = errors.New("choose one at least")

// Choices asks for any number of the labels and returns their indices. A
// required question needs one at least.
func (Terminal) Choices(message string, labels []string, required bool) ([]int, error) {
	var indices []int
	validate := func(chosen []int) error {
		if required && len(chosen) == 0 {
			return errNoChoice
		}
		return nil
	}
	selection := huh.NewMultiSelect[int]().Title(message).Options(options(labels)...).Validate(validate).Value(&indices)
	return indices, answered(selection.Run())
}

// YesNo asks a yes or no question with the given answer preselected.
func (Terminal) YesNo(message string, initial bool) (bool, error) {
	answer := initial
	confirm := huh.NewConfirm().Title(message).Affirmative("Yes").Negative("No").Value(&answer)
	return answer, answered(confirm.Run())
}
