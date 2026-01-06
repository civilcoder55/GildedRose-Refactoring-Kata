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
