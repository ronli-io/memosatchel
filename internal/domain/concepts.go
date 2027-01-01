package domain

import (
	"slices"
	"strings"
)

// ConceptAlternatives returns up to three related words for a single English
// search term. Keep the vocabulary fixed and independent of vault contents.
func ConceptAlternatives(term string) []string {
	for i := range len(term) {
		if term[i] >= 128 {
			return nil
		}
	}
	term = strings.ToLower(term)
	for _, group := range conceptGroups {
		if i := slices.Index(group, term); i >= 0 {
			return slices.Delete(slices.Clone(group), i, i+1)
		}
	}
	return nil
}

var conceptGroups = [][]string{
	{"move", "moves", "transfer", "transfers"},
	{"stock", "inventory"},
	{"warehouse", "depot"},
	{"cancel", "cancelled", "canceled", "cancellation"},
	{"order", "orders"},
	{"code", "codes", "barcode", "barcodes"},
	{"vendor", "supplier"},
	{"expiry", "expiration"},
	{"cost", "price"},
	{"shipment", "delivery"},
	{"employer", "company"},
	{"rewards", "points"},
}
