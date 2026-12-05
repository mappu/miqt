package main

import (
	"fmt"
	"strings"
)

func (p CppParameter) renderTypeForMethod() string {
	return strings.NewReplacer(" ", "", "::", "").Replace(p.ParameterType)
}

// transformOverloads renames a single overloaded item.
// If its proposal name collides with an existing name, it renames the item
// and records the new name in existing. existing is a map of already-seen
// names used to detect collisions.
// Overload transforms happen at the CABI level, so names are compared using
// CabiMethodName().
func transformOverloads(m *CppMethod, existing map[string]struct{}, originalProposal string) {
	if _, ok := existing[originalProposal]; !ok {
		existing[originalProposal] = struct{}{}
		return // No collision
	}

	// Collision - rename
	// Try "With{Type}" naming for single-parameter items
	if len(m.Parameters) == 1 {
		p := m.Parameters[0]
		var proposedName string
		if len(p.ParameterName) > 1 && !strings.HasPrefix(p.ParameterName, "param") {
			proposedName = originalProposal + "With" + titleCase(p.ParameterName)
		} else {
			proposedName = originalProposal + "With" + titleCase(p.renderTypeForMethod())
		}
		if _, ok := existing[proposedName]; !ok {
			existing[proposedName] = struct{}{}
			m.Rename(proposedName)
			return
		}
	}

	// Fall back to numeric suffix
	ctr := 2
	for {
		proposedName := fmt.Sprintf("%s%d", originalProposal, ctr)
		if _, ok := existing[proposedName]; !ok {
			existing[proposedName] = struct{}{}
			m.Rename(proposedName)
			return
		}
		ctr++
	}
}

// astTransformOverloads renames methods if another method exists with the same
// CABI name.
func astTransformOverloads(parsed *CppParsedHeader) {
	for i := range parsed.Classes {
		c := &parsed.Classes[i]
		existing := map[string]struct{}{}

		ptrs := make([]*CppMethod, len(c.Methods))
		for j := range c.Methods {
			ptrs[j] = &c.Methods[j]
		}
		for _, m := range ptrs {
			transformOverloads(m, existing, m.CabiMethodName())
		}
	}
}

// astTransformOverloadFunctions renames free functions if another function
// exists with the same Go-safe name.
// Have to use the Go method name for disambiguation to block struct<-->function collisions
func astTransformOverloadFunctions(parsed *CppParsedHeader, existingNames map[string]struct{}) {
	ptrs := make([]*CppMethod, len(parsed.Functions))
	for j := range parsed.Functions {
		ptrs[j] = &parsed.Functions[j]
	}
	for _, fn := range ptrs {
		transformOverloads(fn, existingNames, fn.goMethodName())
	}
}
