package gildedrose

type Item struct {
	Name    string
	SellIn  int
	Quality int
}

const (
	SulfurasHandOfRagnaros = "Sulfuras, Hand of Ragnaros"
	AgedBrie               = "Aged Brie"
	BackstagePasses        = "Backstage passes to a TAFKAL80ETC concert"
)

func UpdateQuality(items []*Item) {
	for i := 0; i < len(items); i++ {
		// order is important
		handleQuality(items[i])

		decreaseSellIn(items[i])

		handleQualityForNegativeSellIn(items[i])
	}
}

func handleQuality(item *Item) {
	if (item.Name == AgedBrie || item.Name == BackstagePasses) && item.Quality < 50 {
		item.Quality = item.Quality + 1
		if item.Name == BackstagePasses && item.Quality < 50 && item.SellIn < 11 {
			item.Quality = item.Quality + 1
		}
		return
	}

	if item.Name != SulfurasHandOfRagnaros && item.Quality > 0 {
		item.Quality = item.Quality - 1
	}
}

func decreaseSellIn(item *Item) {
	if item.Name == SulfurasHandOfRagnaros {
		return
	}

	item.SellIn--
}

func handleQualityForNegativeSellIn(item *Item) {
	if item.SellIn >= 0 {
		return
	}

	if item.Name == AgedBrie && item.Quality < 50 {
		item.Quality = item.Quality + 1
		return
	}

	if item.Name == BackstagePasses {
		item.Quality = 0
		return
	}

	if item.Name != SulfurasHandOfRagnaros && item.Quality > 0 {
		item.Quality = item.Quality - 1
	}
}
