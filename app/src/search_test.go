package main

import "js:./browser.d.ts"
import "testing"

// fakeFuse returns an object with the only Fuse method performSearch uses.
func fakeFuse(items []FuseItem) FuseInstance {
	return any(map[string]any{
		"search": func(q string) []FuseResult {
			out := []FuseResult{}
			for _, it := range items {
				out = append(out, map[string]any{"item": it})
			}
			return out
		},
	}).(FuseInstance)
}

func searchItem(id string, tags []string) FuseItem {
	return map[string]any{
		"id":          id,
		"title":       "Title " + id,
		"description": "Desc " + id,
		"tags":        tags,
		"kind":        "blog",
		"url":         "/blog/" + id,
	}
}

func TestPerformSearch(t *testing.T) {
	prevMin, prevFuse := site.Search.MinChars, fuseInstance
	defer func() {
		site.Search.MinChars = prevMin
		fuseInstance = prevFuse
	}()
	site.Search.MinChars = 0

	t.Run("nil index returns empty", func(t *testing.T) {
		fuseInstance = nil
		if got := performSearch("anything"); len(got) != 0 {
			t.Errorf("expected no results, got %d", len(got))
		}
	})

	t.Run("empty and whitespace queries return empty", func(t *testing.T) {
		fuseInstance = fakeFuse([]FuseItem{searchItem("a", []string{})})
		if got := performSearch(""); len(got) != 0 {
			t.Errorf("empty query returned %d", len(got))
		}
		if got := performSearch("   "); len(got) != 0 {
			t.Errorf("whitespace query returned %d", len(got))
		}
	})

	t.Run("below configured min chars returns empty", func(t *testing.T) {
		fuseInstance = fakeFuse([]FuseItem{searchItem("a", []string{})})
		site.Search.MinChars = 3
		if got := performSearch("go"); len(got) != 0 {
			t.Errorf("short query returned %d", len(got))
		}
		if got := performSearch("gof"); len(got) != 1 {
			t.Errorf("min-length query returned %d", len(got))
		}
		site.Search.MinChars = 0
	})

	t.Run("maps item fields and tags", func(t *testing.T) {
		fuseInstance = fakeFuse([]FuseItem{searchItem("gofront", []string{"go", "js"})})
		got := performSearch("gofront")
		if len(got) != 1 {
			t.Fatalf("expected 1 result, got %d", len(got))
		}
		r := got[0]
		if r.ID != "gofront" || r.Title != "Title gofront" || r.Description != "Desc gofront" || r.ItemType != "blog" || r.Url != "/blog/gofront" {
			t.Errorf("unexpected mapping: %+v", r)
		}
		if len(r.Tags) != 2 || r.Tags[0] != "go" || r.Tags[1] != "js" {
			t.Errorf("tags = %v", r.Tags)
		}
	})

	t.Run("caps results at eight", func(t *testing.T) {
		items := []FuseItem{}
		for i := 0; i < 12; i++ {
			items = append(items, searchItem("item-"+string(rune('a'+i)), []string{}))
		}
		fuseInstance = fakeFuse(items)
		if got := performSearch("item"); len(got) != 8 {
			t.Errorf("expected 8 results, got %d", len(got))
		}
	})
}

func TestSearchKeyboardNavigation(t *testing.T) {
	prevResults, prevIdx := searchResults, searchSelectedIndex.Get()
	defer func() {
		searchResults = prevResults
		searchSelectedIndex.Set(prevIdx)
	}()

	searchResults = []SearchResultItem{
		{ID: "1", Title: "First", Url: "/blog/1"},
		{ID: "2", Title: "Second", Url: "/blog/2"},
		{ID: "3", Title: "Third", Url: "/blog/3"},
	}
	searchSelectedIndex.Set(-1)

	if searchHasSelection() {
		t.Errorf("expected false for index -1")
	}

	searchSelectNext()
	if searchSelectedIndex.Get() != 0 || !searchHasSelection() {
		t.Errorf("expected index 0, got %d", searchSelectedIndex.Get())
	}

	searchSelectNext()
	if searchSelectedIndex.Get() != 1 {
		t.Errorf("expected index 1, got %d", searchSelectedIndex.Get())
	}

	searchSelectPrev()
	if searchSelectedIndex.Get() != 0 {
		t.Errorf("expected index 0, got %d", searchSelectedIndex.Get())
	}

	searchSelectPrev() // wraps to last
	if searchSelectedIndex.Get() != 2 {
		t.Errorf("expected wrap to last index 2, got %d", searchSelectedIndex.Get())
	}

	searchSelectNext() // wraps to first
	if searchSelectedIndex.Get() != 0 {
		t.Errorf("expected wrap to first index 0, got %d", searchSelectedIndex.Get())
	}
}
