package config

import (
	"fmt"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/versions"
	"github.com/pkgshed/wandelzeug/internal/yamlvalue"
)

// BreakingPolicy says whether the changes of a kind break compatibility:
// always, never, or as the author of each change says, which "new" asks.
type BreakingPolicy string

const (
	AlwaysBreaks BreakingPolicy = "yes"
	NeverBreaks  BreakingPolicy = "no"
	AskBreaking  BreakingPolicy = "ask"
)

var breakingPolicies = []string{string(AlwaysBreaks), string(NeverBreaks), string(AskBreaking)}

// Kind is a kind of change, such as Added. Its bump drives "auto"
// versions, and its breaking policy decides whether its changes break
// compatibility. A kind bumps the major version exactly when it always
// breaks. An empty Bump means that the kind raises no part of a version.
type Kind struct {
	Label    string
	Bump     versions.Bump
	Breaking BreakingPolicy
}

// FindKind finds a kind by its label, ignoring case and surrounding spaces.
func FindKind(kinds []Kind, label string) (Kind, bool) {
	wanted := strings.ToLower(strings.TrimSpace(label))
	for _, kind := range kinds {
		if strings.ToLower(kind.Label) == wanted {
			return kind, true
		}
	}
	return Kind{}, false
}

// ResolveKind finds a configured kind by its label, ignoring case.
func ResolveKind(kinds []Kind, label string) (Kind, error) {
	kind, ok := FindKind(kinds, label)
	if !ok {
		known := strings.Join(stringsOf(kinds, func(kind Kind) string { return kind.Label }), ", ")
		return Kind{}, fmt.Errorf("unknown kind %q, expected one of: %s", label, known)
	}
	return kind, nil
}

// defaultKinds are the kinds of Keep a Changelog, in its order. A removal
// always breaks compatibility, and a change or a fix may, so "new" asks
// for those.
func defaultKinds() []Kind {
	return []Kind{
		{Label: "Added", Bump: versions.Minor, Breaking: NeverBreaks},
		{Label: "Changed", Bump: versions.Minor, Breaking: AskBreaking},
		{Label: "Deprecated", Bump: versions.Minor, Breaking: NeverBreaks},
		{Label: "Removed", Bump: versions.Major, Breaking: AlwaysBreaks},
		{Label: "Fixed", Bump: versions.Patch, Breaking: AskBreaking},
		{Label: "Security", Bump: versions.Patch, Breaking: NeverBreaks},
	}
}

// statedKind is a kind as its mapping states it, before settleKind.
type statedKind struct {
	label    string
	bump     versions.Bump
	breaking BreakingPolicy
}

// contradictsMajorBump reports a kind that states both a bump and a policy
// that disagree, since only breaking changes bump the major version.
func (k statedKind) contradictsMajorBump() bool {
	bothStated := k.bump != "" && k.breaking != ""
	if !bothStated {
		return false
	}
	bumpsMajor := k.bump == versions.Major
	alwaysBreaks := k.breaking == AlwaysBreaks
	return bumpsMajor != alwaysBreaks
}

// settle settles the bump and the breaking policy of a kind. A major bump
// breaks compatibility by definition, so "bump: major" means "breaking:
// yes", and a kind that always breaks bumps the major version.
func (k statedKind) settle() Kind {
	alwaysBreaks := k.breaking == AlwaysBreaks || k.bump == versions.Major
	if alwaysBreaks {
		return Kind{Label: k.label, Bump: versions.Major, Breaking: AlwaysBreaks}
	}
	breaking := k.breaking
	if breaking == "" {
		breaking = NeverBreaks
	}
	return Kind{Label: k.label, Bump: k.bump, Breaking: breaking}
}

// breakingPolicy reads a policy. true and false stand for yes and no, as
// YAML 1.1 tools write them.
func (d *decoder) breakingPolicy(value any, path settingPath) (BreakingPolicy, bool) {
	if flag, isBool := value.(bool); isBool {
		if flag {
			return AlwaysBreaks, true
		}
		return NeverBreaks, true
	}
	policy, ok := d.choice(value, path, breakingPolicies)
	return BreakingPolicy(policy), ok
}

func bumpNames() []string {
	return stringsOf(versions.Bumps, func(bump versions.Bump) string { return string(bump) })
}

// kind reads one kind. A bare label stands for a kind without a bump.
func (d *decoder) kind(value any, path settingPath) (Kind, bool) {
	if label, isLabel := value.(string); isLabel {
		mapping := yamlvalue.NewMapping()
		mapping.Set("label", label)
		value = mapping
	}
	reader, ok := d.openMapping(value, path, "must be a label or a mapping")
	if !ok {
		return Kind{}, false
	}

	clean := d.mark()
	var stated statedKind
	if label, present := reader.required("label"); present {
		stated.label, _ = d.nonEmptyText(label, path.key("label"))
	}
	if bump, present := reader.optional("bump"); present {
		name, _ := d.choice(bump, path.key("bump"), bumpNames())
		stated.bump = versions.Bump(name)
	}
	if breaking, present := reader.optional("breaking"); present {
		stated.breaking, _ = d.breakingPolicy(breaking, path.key("breaking"))
	}
	reader.finish()
	if !clean() {
		return Kind{}, false
	}

	if stated.contradictsMajorBump() {
		d.report(path, fmt.Sprintf(
			"bump: %s and breaking: %s contradict, since only breaking changes bump the major version",
			stated.bump, stated.breaking,
		))
		return Kind{}, false
	}
	return stated.settle(), true
}

// kinds reads the list of kinds, which must hold at least one kind and no
// label twice, ignoring case.
func (d *decoder) kinds(value any, path settingPath) []Kind {
	items, ok := d.list(value, path, "must be a list")
	if !ok {
		return nil
	}

	clean := d.mark()
	kinds := make([]Kind, 0, len(items))
	for index, item := range items {
		if kind, ok := d.kind(item, path.index(index)); ok {
			kinds = append(kinds, kind)
		}
	}
	if !clean() {
		return nil
	}

	if len(kinds) == 0 {
		d.report(path, "must be a non-empty list")
		return nil
	}
	labels := stringsOf(kinds, func(kind Kind) string { return kind.Label })
	if duplicate, found := findDuplicate(lowerCased(labels)); found {
		d.report(path, fmt.Sprintf("duplicate label %q", duplicate))
		return nil
	}
	return kinds
}
