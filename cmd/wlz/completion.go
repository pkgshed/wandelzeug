package main

import (
	"slices"
	"strings"

	"github.com/alecthomas/kong"
)

type completionCmd struct {
	Shell string   `arg:"" name:"shell" enum:"bash,zsh,fish,pwsh,nu" placeholder:"SHELL" help:"The shell: bash, zsh, fish, pwsh, or nu."`
	Words []string `arg:"" name:"words" optional:"" passthrough:"" help:"The words of a command line, after --, to print their suggestions instead of the script."`
}

func (completionCmd) Help() string {
	return `Prints a completion script for the shell. With the script installed, Tab completes the commands of wlz, their options, the bumps, and the directory of -C. The script asks "wlz completion SHELL -- WORDS" for the suggestions.`
}

// directoriesMarker asks the script to complete directories.
const directoriesMarker = ":dirs:"

func (c *completionCmd) Run(rt *runtime, app *kong.Kong) error {
	words := c.Words
	if len(words) > 0 && words[0] == "--" {
		words = words[1:]
	}
	if len(c.Words) == 0 {
		rt.Println(completionScripts[c.Shell])
		return nil
	}
	rt.PrintLines(suggest(app.Model.Node, words))
	return nil
}

// flagExcluder lets a command leave out flags that do not go with the
// flags that a command line holds already.
type flagExcluder interface {
	excludedFlags(given []string) []string
}

// excludedFlags leaves out the modes of new that the given flags rule out.
func (newCmd) excludedFlags(given []string) []string {
	modes := []string{"resume", "empty", "reason"}
	content := []string{"kind", "body", "meta", "breaking", "no-breaking", "edit"}
	switch {
	case slices.Contains(given, "resume"):
		return append(modes, content...)
	case slices.Contains(given, "empty") || slices.Contains(given, "reason"):
		return append([]string{"resume"}, content...)
	case slices.ContainsFunc(given, func(name string) bool { return slices.Contains(content, name) }):
		return modes
	}
	return nil
}

// completionState is where the words of a command line lead.
type completionState struct {
	node *kong.Node
	// givenFlags lists the long names of the flags so far.
	givenFlags []string
	// positionals counts the arguments of the command so far.
	positionals int
	// valueOf is the flag whose value comes next, or nil.
	valueOf *kong.Flag
}

// flagsOf lists the flags of a node and of the nodes above it, which kong
// accepts after the command too.
func flagsOf(node *kong.Node) []*kong.Flag {
	var flags []*kong.Flag
	for current := node; current != nil; current = current.Parent {
		flags = append(flags, current.Flags...)
	}
	return flags
}

func findFlag(node *kong.Node, word string) *kong.Flag {
	name, _, _ := strings.Cut(word, "=")
	for _, flag := range flagsOf(node) {
		isLong := name == "--"+flag.Name
		isShort := flag.Short != 0 && name == "-"+string(flag.Short)
		if isLong || isShort {
			return flag
		}
	}
	return nil
}

func findCommand(node *kong.Node, word string) *kong.Node {
	for _, child := range node.Children {
		if child.Type == kong.CommandNode && (child.Name == word || slices.Contains(child.Aliases, word)) {
			return child
		}
	}
	return nil
}

// walk follows the words that the user completed already.
func walk(root *kong.Node, words []string) completionState {
	state := completionState{node: root}
	for _, word := range words {
		if state.valueOf != nil {
			state.valueOf = nil
			continue
		}
		if strings.HasPrefix(word, "-") {
			flag := findFlag(state.node, word)
			if flag == nil {
				continue
			}
			state.givenFlags = append(state.givenFlags, flag.Name)
			takesValue := !flag.IsBool() && !strings.Contains(word, "=")
			if takesValue {
				state.valueOf = flag
			}
			continue
		}
		if child := findCommand(state.node, word); child != nil {
			state = completionState{node: child, givenFlags: state.givenFlags}
			continue
		}
		state.positionals++
	}
	return state
}

// valuesOf lists the values that an option or argument accepts, from its
// enum or its complete tag. A complete tag of "dirs" asks for directories.
func valuesOf(value *kong.Value) []string {
	if value.Tag != nil && value.Tag.Has("complete") {
		return strings.Split(value.Tag.Get("complete"), ",")
	}
	if value.Enum != "" {
		return strings.Split(value.Enum, ",")
	}
	return nil
}

func withPrefix(candidates []string, prefix string) []string {
	var matching []string
	for _, candidate := range candidates {
		if strings.HasPrefix(candidate, prefix) {
			matching = append(matching, candidate)
		}
	}
	return matching
}

// suggestValues suggests the values of an option or argument.
func suggestValues(value *kong.Value, prefix string) []string {
	values := valuesOf(value)
	if slices.Equal(values, []string{"dirs"}) {
		return []string{directoriesMarker + prefix}
	}
	return withPrefix(values, prefix)
}

// suggestFlags suggests the long names of the flags that may come next.
func suggestFlags(state completionState, prefix string) []string {
	var excluded []string
	if excluder, ok := state.node.Target.Addr().Interface().(flagExcluder); ok {
		excluded = excluder.excludedFlags(state.givenFlags)
	}

	var names []string
	for _, flag := range flagsOf(state.node) {
		repeatable := flag.IsSlice()
		alreadyGiven := slices.Contains(state.givenFlags, flag.Name) && !repeatable
		if flag.Hidden || alreadyGiven || slices.Contains(excluded, flag.Name) || flag.Name == "help" {
			continue
		}
		names = append(names, "--"+flag.Name)
	}
	return withPrefix(names, prefix)
}

// suggestArguments suggests the commands below a node, or the values of
// its next argument.
func suggestArguments(state completionState, prefix string) []string {
	var commands []string
	for _, child := range state.node.Children {
		if child.Type == kong.CommandNode && !child.Hidden {
			commands = append(commands, child.Name)
		}
	}
	if len(commands) > 0 {
		return withPrefix(commands, prefix)
	}
	if state.positionals < len(state.node.Positional) {
		return suggestValues(state.node.Positional[state.positionals], prefix)
	}
	return nil
}

// suggest lists the suggestions for the last word of a command line, which
// the user types, after the words before it.
func suggest(root *kong.Node, words []string) []string {
	prefix := words[len(words)-1]
	state := walk(root, words[:len(words)-1])
	switch {
	case state.valueOf != nil:
		return suggestValues(state.valueOf.Value, prefix)
	case strings.HasPrefix(prefix, "-"):
		return suggestFlags(state, prefix)
	}
	return suggestArguments(state, prefix)
}

// completionScripts are the scripts that register the completion of wlz
// in each shell. Each asks wlz for the suggestions of the command line.
var completionScripts = map[string]string{
	"bash": `# The completion of wlz for bash, which "wlz completion bash" prints.
_wlz() {
    local IFS=$'\n'
    local suggestions
    suggestions=($(wlz completion bash -- "${COMP_WORDS[@]:1:COMP_CWORD}" 2>/dev/null))
    if [[ ${suggestions[0]} == :dirs:* ]]; then
        COMPREPLY=($(compgen -d -- "${COMP_WORDS[COMP_CWORD]}"))
    else
        COMPREPLY=("${suggestions[@]}")
    fi
}
complete -o filenames -F _wlz -- wlz`,

	"zsh": `#compdef wlz
# The completion of wlz for zsh, which "wlz completion zsh" prints.
_wlz() {
    local -a suggestions
    suggestions=("${(@f)$(wlz completion zsh -- "${(@)words[2,CURRENT]}" 2>/dev/null)}")
    if [[ ${suggestions[1]} == :dirs:* ]]; then
        _files -/
    elif (( ${#suggestions} > 0 )) && [[ -n ${suggestions[1]} ]]; then
        compadd -- "${suggestions[@]}"
    fi
}
if [[ ${funcstack[1]} == _wlz ]]; then
    _wlz "$@"
else
    compdef _wlz wlz
fi`,

	"fish": `# The completion of wlz for fish, which "wlz completion fish" prints.
function __wlz_complete
    set -l words (commandline -opc)[2..-1] (commandline -ct)
    set -l suggestions (wlz completion fish -- $words 2>/dev/null)
    if string match -q -- ':dirs:*' $suggestions[1]
        __fish_complete_directories (commandline -ct)
    else
        printf '%s\n' $suggestions
    end
end
complete -c wlz -f -a '(__wlz_complete)'`,

	"pwsh": `# The completion of wlz for PowerShell, which "wlz completion pwsh" prints.
Register-ArgumentCompleter -Native -CommandName wlz -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $words = @($commandAst.CommandElements |
        Where-Object { $_.Extent.EndOffset -le $cursorPosition } |
        Select-Object -Skip 1 |
        ForEach-Object { $_.ToString() })
    if ($wordToComplete -eq '') { $words += '' }
    $suggestions = @(wlz completion pwsh -- @words 2>$null)
    if ($suggestions.Count -gt 0 -and $suggestions[0].StartsWith(':dirs:')) {
        Get-ChildItem -Directory -Path "$wordToComplete*" | ForEach-Object {
            [System.Management.Automation.CompletionResult]::new($_.Name, $_.Name, 'ProviderContainer', $_.Name)
        }
        return
    }
    $suggestions | ForEach-Object {
        [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
    }
}`,

	"nu": `# The completion of wlz for Nushell, which "wlz completion nu" prints.
def "nu-complete wlz" [context: string] {
    let words = ($context | split row -r '\s+' | skip 1)
    let suggestions = (^wlz completion nu -- ...$words | lines)
    if (($suggestions | length) > 0) and ($suggestions | first | str starts-with ':dirs:') {
        let prefix = ($words | last)
        return (ls -a | where type == dir | get name | where {|name| $name starts-with $prefix })
    }
    $suggestions
}

export extern "wlz" [...words: string@"nu-complete wlz"]`,
}
