package gildedrose

type Item struct {
	Name            string
	SellIn, Quality int
}

func UpdateQuality(items []*Item) {
	for i := 0; i < len(items); i++ {

		if items[i].Name != "Aged Brie" && items[i].Name != "Backstage passes to a TAFKAL80ETC concert" {
			notAgedOrBackstage(items[i])
		} else {
			if items[i].Quality < 50 {
				items[i].Quality = items[i].Quality + 1
				if items[i].Name == "Backstage passes to a TAFKAL80ETC concert" && items[i].Quality < 50 && items[i].SellIn < 11 {
					items[i].Quality = items[i].Quality + 1
				}
			}
		}

		if items[i].Name != "Sulfuras, Hand of Ragnaros" {
			items[i].SellIn = items[i].SellIn - 1
		}

		if items[i].SellIn < 0 {
			negativeSellIn(items[i])
		}
	}

}

func notAgedOrBackstage(item *Item) {
	if item.Quality > 0 && item.Name != "Sulfuras, Hand of Ragnaros" {
		item.Quality = item.Quality - 1
	}
}

func negativeSellIn(item *Item) {
	if item.Name == "Aged Brie" {
		if item.Quality < 50 {
			item.Quality = item.Quality + 1
		}
	} else {
		if item.Name != "Backstage passes to a TAFKAL80ETC concert" {
			if item.Name != "Sulfuras, Hand of Ragnaros" && item.Quality > 0 {
				item.Quality = item.Quality - 1
			}
		} else {
			item.Quality = 0
		}
	}
}
