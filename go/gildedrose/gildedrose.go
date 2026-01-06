package gildedrose

type Item struct {
	Name    string
	SellIn  int
	Quality int
}

func (item *Item) incrementQualityIfLessThan50() {
	if item.Quality < 50 {
		item.Quality++
	}
}

func (item *Item) safeDecrementQuality() { // will not hit below 0
	if item.Quality > 0 {
		item.Quality--
	}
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
	if item.Name == BackstagePasses {
		item.incrementQualityIfLessThan50()
		if item.SellIn < 11 {
			item.incrementQualityIfLessThan50()
		}
		if item.SellIn < 6 {
			item.incrementQualityIfLessThan50()
		}
		return
	}

	if item.Name == AgedBrie {
		item.incrementQualityIfLessThan50()
		return
	}

	if item.Name != SulfurasHandOfRagnaros {
		item.safeDecrementQuality()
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

	if item.Name == AgedBrie {
		item.incrementQualityIfLessThan50()
		return
	}

	if item.Name == BackstagePasses {
		item.Quality = 0
		return
	}

	if item.Name != SulfurasHandOfRagnaros {
		item.safeDecrementQuality()
	}
}
