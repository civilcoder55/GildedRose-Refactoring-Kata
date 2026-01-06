package gildedrose

type Updater interface {
	UpdateQuality()
}

type SulfurasHandOfRagnarosUpdater struct {
	*Item
}

func (u *SulfurasHandOfRagnarosUpdater) UpdateQuality() {
	return
}

type AgedBrieUpdater struct {
	*Item
}

func (u *AgedBrieUpdater) UpdateQuality() {
	u.Item.incrementQualityIfLessThan50()

	u.Item.SellIn--

	if u.Item.SellIn < 0 {
		u.Item.incrementQualityIfLessThan50()
	}
}

type BackstagePassesUpdater struct {
	*Item
}

func (u *BackstagePassesUpdater) UpdateQuality() {
	u.Item.incrementQualityIfLessThan50()
	if u.Item.SellIn < 11 {
		u.Item.incrementQualityIfLessThan50()
	}
	if u.Item.SellIn < 6 {
		u.Item.incrementQualityIfLessThan50()
	}

	u.Item.SellIn--

	if u.Item.SellIn < 0 {
		u.Item.Quality = 0
	}
}

type GenralItemUpdater struct {
	*Item
}

func (u *GenralItemUpdater) UpdateQuality() {
	u.Item.safeDecrementQuality()

	u.Item.SellIn--

	if u.Item.SellIn < 0 {
		u.Item.safeDecrementQuality()
	}
}

func UpdateQuality(items []*Item) {
	for i := 0; i < len(items); i++ {
		itemUpdaterFactory(items[i]).UpdateQuality()
	}
}

func itemUpdaterFactory(item *Item) Updater {
	switch item.Name {
	case "Backstage passes to a TAFKAL80ETC concert":
		return &BackstagePassesUpdater{item}
	case "Aged Brie":
		return &AgedBrieUpdater{item}
	case "Sulfuras, Hand of Ragnaros":
		return &SulfurasHandOfRagnarosUpdater{item}
	default:
		return &GenralItemUpdater{item}
	}
}
