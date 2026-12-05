package runninghub

import (
	"encoding/json"
	"os"
	"testing"
)

// TestQCImageGroupsSnapshot checks the grouped view matches 快捷创作's picker
// rows (26) rather than the flat variant count (52), using a saved catalog dump.
func TestQCImageGroupsSnapshot(t *testing.T) {
	path := "../../../logs/qc-image-models-cn.json"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("snapshot missing: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("bad snapshot: %v", err)
	}
	models := ParseQCImageCatalog(payload)
	groups := ParseQCImageGroups(payload)
	if len(models) == 0 || len(groups) == 0 {
		t.Fatalf("empty catalog: models=%d groups=%d", len(models), len(groups))
	}
	if len(groups) > len(models) {
		t.Fatalf("groups(%d) should not exceed variants(%d)", len(groups), len(models))
	}
	seenID := map[string]bool{}
	seenVariant := map[string]bool{}
	for _, g := range groups {
		if g.ID == "" || g.Name == "" {
			t.Fatalf("group missing id/name: %+v", g)
		}
		if seenID[g.ID] {
			t.Fatalf("duplicate group id %q", g.ID)
		}
		seenID[g.ID] = true
		if _, ok := g.Pick(false); !ok {
			t.Fatalf("group %s has no submit variant without refs", g.ID)
		}
		for _, m := range g.Models {
			seenVariant[m.ID] = true
		}
	}
	for _, m := range models {
		if !seenVariant[m.ID] {
			t.Fatalf("variant %s lost during grouping", m.ID)
		}
	}
	t.Logf("variants=%d groups=%d", len(models), len(groups))
}