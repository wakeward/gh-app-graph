package data

import (
	"fmt"
	"sort"
	"testing"
)

func TestLoadToxicCombinations_EmbeddedCatalog(t *testing.T) {
	combos, err := LoadToxicCombinations()
	if err != nil {
		t.Fatal(err)
	}
	if len(combos) != 19 {
		t.Fatalf("expected 19 embedded toxic combinations, got %d", len(combos))
	}
}

func TestToxicCombinationGrantSetsAreUnique(t *testing.T) {
	combos, err := LoadToxicCombinations()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, c := range combos {
		parts := make([]string, 0, len(c.Permissions))
		for _, g := range c.Permissions {
			parts = append(parts, fmt.Sprintf("%s:%s", g.APIKey, g.Access))
		}
		sort.Strings(parts)
		key := fmt.Sprintf("%v", parts)
		if prev, ok := seen[key]; ok {
			t.Fatalf("grant set %s is shared by %s and %s", key, prev, c.ID)
		}
		seen[key] = c.ID
	}
}

func TestLoadResolvedPermissions_EmbeddedCatalog(t *testing.T) {
	perms, err := LoadResolvedPermissions()
	if err != nil {
		t.Fatal(err)
	}
	if len(perms) != 106 {
		t.Fatalf("expected 106 embedded permissions, got %d", len(perms))
	}
}
