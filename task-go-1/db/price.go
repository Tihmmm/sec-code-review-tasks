package db

import "errors"

type PriceRepository struct{}

type Price interface {
	LookupPriceCents(sku string) (int, error)
}

// LookupPriceCents pretend this is taken from a real db
func (p *PriceRepository) LookupPriceCents(sku string) (int, error) {
	switch sku {
	case "GIFT-CARD-20":
		return 2000, nil
	case "GAME-DELUXE":
		return 4999, nil
	default:
		return 0, errors.New("invalid Sku")
	}
}
