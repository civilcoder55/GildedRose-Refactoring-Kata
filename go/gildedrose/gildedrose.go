package gildedrose

type Item struct {
	Name            string
	SellIn, Quality int
}

func UpdateQuality(items []*Item) {
	for i := 0; i < len(items); i++ {
		handleQuality(items[i])

		if items[i].Name != "Sulfuras, Hand of Ragnaros" {
			items[i].SellIn = items[i].SellIn - 1
		}

		if items[i].SellIn < 0 {
			negativeSellIn(items[i])
		}
	}
}

func handleQuality(item *Item) {
	if item.Name == "Aged Brie" || item.Name == "Backstage passes to a TAFKAL80ETC concert" {
		if item.Quality < 50 {
			item.Quality = item.Quality + 1
			if item.Name == "Backstage passes to a TAFKAL80ETC concert" && item.Quality < 50 && item.SellIn < 11 {
				item.Quality = item.Quality + 1
			}
		}
	} else {
		if item.Quality > 0 && item.Name != "Sulfuras, Hand of Ragnaros" {
			item.Quality = item.Quality - 1
		}
	}
}
func negativeSellIn(item *Item) {
	if item.Name == "Aged Brie" && item.Quality < 50 {
		item.Quality = item.Quality + 1
		return
	}

	if item.Name == "Backstage passes to a TAFKAL80ETC concert" {
		item.Quality = 0
		return
	}

	if item.Name != "Sulfuras, Hand of Ragnaros" && item.Quality > 0 {
		item.Quality = item.Quality - 1
	}
}
