package gameitems

import (
	"image"
	"testing"
)

func TestTreeAreaTreesExposeAnimalKeepOutRect(t *testing.T) {
	ctx := newTestCtx()
	area, err := NewTreeAreaItem(ctx, 100, 100, 600, 300, "patch", nil)
	if err != nil {
		t.Fatalf("NewTreeAreaItem: %v", err)
	}
	want := image.Rect(100, 100, 700, 400)
	for _, tree := range area.Trees() {
		got, ok := tree.AnimalKeepOutRect()
		if !ok {
			t.Fatalf("tree %q has no animal keep-out rect", tree.ID())
		}
		if got != want {
			t.Errorf("tree %q keep-out = %v; want %v", tree.ID(), got, want)
		}
	}
}

func TestStandaloneTreeHasNoAnimalKeepOutRect(t *testing.T) {
	ctx := newTestCtx()
	tree, err := NewTreeItem(ctx, 100, 100, "tree-1", nil)
	if err != nil {
		t.Fatalf("NewTreeItem: %v", err)
	}
	if _, ok := tree.AnimalKeepOutRect(); ok {
		t.Error("standalone tree returned an animal keep-out rect; want none")
	}
}
