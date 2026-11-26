// Package git runs git, and turns a git remote into the web address of its
// repository.
package git

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

// Error is a git command that failed: the command, the reason that git
// gave on standard error, and its exit status, which is -1 when git did not
// run.
type Error struct {
	Args     []string
	Reason   string
	ExitCode int
}

func (e *Error) Error() string {
	return fmt.Sprintf("git %s: %s", strings.Join(e.Args, " "), e.Reason)
}

// Run runs git in a directory and returns its standard output. A failure
// is an *Error that names the command and the reason that git gave.
func Run(directory string, args ...string) (string, error) {
	command := exec.Command("git", args...)
	command.Dir = directory
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr

	if err := command.Run(); err != nil {
		reason := strings.TrimSpace(stderr.String())
		if reason == "" {
			reason = err.Error()
		}
		exitCode := -1
		var exitError *exec.ExitError
		if errors.As(err, &exitError) {
			exitCode = exitError.ExitCode()
		}
		return "", &Error{Args: args, Reason: reason, ExitCode: exitCode}
	}
	return stdout.String(), nil
}

// Succeeds runs git in a directory and reports whether it exited with
// status 0, as for "git rev-parse --verify".
func Succeeds(directory string, args ...string) bool {
	command := exec.Command("git", args...)
	command.Dir = directory
	return command.Run() == nil
}

// OriginURL reads the URL of the origin remote as the configuration spells
// it. It reports false without git, a repository or an origin remote. It
// reads the raw setting because "git remote get-url" applies insteadOf
// rewrites, which often point at private SSH host aliases.
func OriginURL(directory string) (string, bool) {
	output, err := Run(directory, "config", "--get", "remote.origin.url")
	if err != nil {
		return "", false
	}
	remote := strings.TrimSpace(output)
	return remote, remote != ""
}

// scpRemote matches the SCP-like form of SSH remotes, such as
// git@codeberg.org:owner/repo.git.
var scpRemote = regexp.MustCompile(`^(?:[^@/\s]+@)?([^:/\s]+):(.+)$`)

var webSchemes = []string{"https", "http", "ssh", "git", "git+ssh"}

// remoteHostAndPath splits a remote into its host and its path. A path
// that starts with "//" belongs to a URL, not to the SCP-like form.
func remoteHostAndPath(remote string) (host, path string, ok bool) {
	if match := scpRemote.FindStringSubmatch(remote); match != nil && !strings.HasPrefix(match[2], "//") {
		return match[1], match[2], true
	}

	parsed, err := url.Parse(remote)
	if err != nil || !slices.Contains(webSchemes, parsed.Scheme) {
		return "", "", false
	}
	return parsed.Hostname(), parsed.EscapedPath(), true
}

// WebURLOfRemote turns a git remote into the https address of its
// repository, such as https://codeberg.org/owner/repo. It drops user names,
// credentials, ports and a ".git" suffix. It reports false for remotes
// without a host or without an owner and a name, such as local paths.
func WebURLOfRemote(remote string) (string, bool) {
	host, rawPath, ok := remoteHostAndPath(strings.TrimSpace(remote))
	if !ok {
		return "", false
	}

	path := strings.TrimSuffix(strings.Trim(rawPath, "/"), ".git")
	hasOwnerAndName := strings.Contains(path, "/")
	if host == "" || !hasOwnerAndName {
		return "", false
	}
	return "https://" + host + "/" + path, true
}
