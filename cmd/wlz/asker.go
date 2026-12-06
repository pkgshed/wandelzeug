package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/pkgshed/grundzeug/prompts"
)

// errCancelled says what a cancelled question of new leaves undone.
var errCancelled = fmt.Errorf("%w, nothing recorded", prompts.ErrCancelled)

// terminalAsker asks the questions of new on the terminal of the process,
// with the questions that the programs of pkgshed share. Those take a
// context, which wlz has no use for: Ctrl+C ends a question as an answer
// would, and nothing else cancels one.
type terminalAsker struct {
	terminal prompts.Terminal
}

// recorded words a cancelled question for new, and leaves other errors
// as they are.
func recorded(err error) error {
	if errors.Is(err, prompts.ErrCancelled) {
		return errCancelled
	}
	return err
}

func (a terminalAsker) Interactive() bool {
	return a.terminal.Interactive()
}

func (a terminalAsker) Text(message, placeholder string, validate func(string) error) (string, error) {
	answer, err := a.terminal.Text(context.Background(), message, placeholder, validate)
	return answer, recorded(err)
}

func (a terminalAsker) Lines(message string, validate func(string) error) (string, error) {
	answer, err := a.terminal.Lines(context.Background(), message, validate)
	return answer, recorded(err)
}

func (a terminalAsker) Choice(message string, labels []string) (int, error) {
	index, err := a.terminal.Choice(context.Background(), message, labels)
	return index, recorded(err)
}

func (a terminalAsker) Choices(message string, labels []string, required bool) ([]int, error) {
	indices, err := a.terminal.Choices(context.Background(), message, labels, required)
	return indices, recorded(err)
}

func (a terminalAsker) YesNo(message string, initial bool) (bool, error) {
	answer, err := a.terminal.YesNo(context.Background(), message, initial)
	return answer, recorded(err)
}
