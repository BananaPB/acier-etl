package pipeline

import (
	"strings"
	"testing"
)

func TestPinIDs(t *testing.T) {
	src := `---
book: mcdm.heroes.v1
---

<!-- @type: class | @id: tactician -->
## Tactician

<!-- @type: ability | @cost: 3 Focus -->
#### Inspiring Strike (3 Focus)

Body.

<!--
  @type: ability
  @subtype: triggered
-->
#### Parry

Body.

<!-- @type: ability | @id: kept-as-is -->
#### Already Pinned

<!-- @type: ability | @scc: mcdm.heroes.v1/custom/code -->
#### Overridden
`
	res, err := PinIDs([]byte(src))
	if err != nil {
		t.Fatalf("PinIDs: %v", err)
	}
	got := string(res.Source)

	for _, want := range []string{
		"<!-- @type: ability | @cost: 3 Focus | @id: inspiring-strike -->\n#### Inspiring Strike (3 Focus)",
		"  @subtype: triggered\n  @id: parry\n-->\n#### Parry",
		"<!-- @type: ability | @id: kept-as-is -->\n",
		"<!-- @type: ability | @scc: mcdm.heroes.v1/custom/code -->\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if res.Pinned != 2 {
		t.Errorf("Pinned = %d, want 2", res.Pinned)
	}

	// Idempotent: a second pass finds nothing left to pin.
	again, err := PinIDs(res.Source)
	if err != nil {
		t.Fatalf("second PinIDs: %v", err)
	}
	if again.Pinned != 0 || string(again.Source) != got {
		t.Errorf("second pass pinned %d and changed the source", again.Pinned)
	}
}
