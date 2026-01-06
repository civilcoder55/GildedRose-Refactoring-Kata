package gildedrose_test

import (
	"testing"

	"github.com/emilybache/gildedrose-refactoring-kata/gildedrose"
)

func Test_UpdateQuality(t *testing.T) {
	var items = []*gildedrose.Item{
		{"fixme", 0, 0},
		// from fixtures
		{"+5 Dexterity Vest", 10, 20},
		{"Aged Brie", 2, 0},
		{"Elixir of the Mongoose", 5, 7},
		{"Sulfuras, Hand of Ragnaros", 0, 80},
		{"Sulfuras, Hand of Ragnaros", -1, 80},
		{"Backstage passes to a TAFKAL80ETC concert", 15, 20},
		{"Backstage passes to a TAFKAL80ETC concert", 10, 49},
		{"Backstage passes to a TAFKAL80ETC concert", 5, 49},
		{"Conjured Mana Cake", 3, 6}, // <-- :O

		// some characterization
		{"Dummy", 7, 15},
		{"Omar", 3, 0},
		{"Omar", 3, 1},

		// mutation tests
		{"Backstage passes to a TAFKAL80ETC concert", 5, 40},
		{"not aged, not backstage, not Sulfuras", -1, 10},
		{"Backstage passes to a TAFKAL80ETC concert", -1, 0},
		{"Aged Brie", -1, 0},
	}
	expected := []*gildedrose.Item{
		{"fixme", -1, 0},
		{"+5 Dexterity Vest", 9, 19},
		{"Aged Brie", 1, 1},
		{"Elixir of the Mongoose", 4, 6},
		{"Sulfuras, Hand of Ragnaros", 0, 80},
		{"Sulfuras, Hand of Ragnaros", -1, 80},
		{"Backstage passes to a TAFKAL80ETC concert", 14, 21},
		{"Backstage passes to a TAFKAL80ETC concert", 9, 50},
		{"Backstage passes to a TAFKAL80ETC concert", 4, 50},
		{"Conjured Mana Cake", 2, 5},
		{"Dummy", 6, 14},
		{"Omar", 2, 0},
		{"Omar", 2, 0},
		{"Backstage passes to a TAFKAL80ETC concert", 4, 43},
		{"not aged, not backstage, not Sulfuras", -2, 8},
		{"Backstage passes to a TAFKAL80ETC concert", -2, 0},
		{"Aged Brie", -2, 2},
	}

	gildedrose.UpdateQuality(items)

	for i, item := range items {
		if item.Name != expected[i].Name || item.SellIn != expected[i].SellIn || item.Quality != expected[i].Quality {
			t.Errorf("Item %d: Expected %+v but got %+v", i, expected[i], item)
		}
	}
}
