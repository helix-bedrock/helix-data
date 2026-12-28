package data_test

import (
	"strings"
	"testing"

	"github.com/helix-bedrock/helix-data/data"
)

// goalPrefix starts the names of the goal components.
const goalPrefix = "minecraft:behavior."

// TestGoalOrder checks that every vanilla entity's goal component has a place in the order, and
// that the order names each goal component once.
func TestGoalOrder(t *testing.T) {
	order, err := data.ReadGoalOrder()
	if err != nil {
		t.Fatal(err)
	}
	rank := map[string]bool{}
	for _, n := range order {
		if !strings.HasPrefix(n, goalPrefix) || rank[n] {
			t.Errorf("goal order: %q is no goal component or comes twice", n)
		}
		rank[n] = true
	}
	entities, err := data.Entities()
	if err != nil {
		t.Fatal(err)
	}
	for id, raw := range entities {
		for _, part := range strings.Split(string(raw), `"`+goalPrefix)[1:] {
			name := goalPrefix + part[:strings.IndexByte(part, '"')]
			if !rank[name] {
				t.Errorf("%s: goal %s has no place in the goal order", id, name)
			}
		}
	}
}
