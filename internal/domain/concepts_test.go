package domain

import (
	"slices"
	"strings"
	"testing"
)

func TestConceptAlternatives(t *testing.T) {
	for _, group := range []string{
		"move moves transfer transfers",
		"stock inventory",
		"warehouse depot",
		"cancel cancelled canceled cancellation",
		"order orders",
		"code codes barcode barcodes",
		"vendor supplier",
		"expiry expiration",
		"cost price",
		"shipment delivery",
		"employer company",
		"rewards points",
	} {
		words := strings.Fields(group)
		for i, word := range words {
			t.Run(word, func(t *testing.T) {
				want := slices.Delete(slices.Clone(words), i, i+1)
				got := ConceptAlternatives(strings.ToUpper(word))
				if len(got) > 3 || !slices.Equal(got, want) {
					t.Fatal("unexpected concept expansion")
				}
				got[0] = "modified"
				if !slices.Equal(ConceptAlternatives(word), want) {
					t.Fatal("caller modified shared vocabulary")
				}
			})
		}
	}
}

func TestConceptLiteralOnly(t *testing.T) {
	for _, term := range []string{"", "AND", "OR", "NOT", "NEAR", "?", "move*", "order?", " stock", "stock ", "stock OR orders", "\"order\"", "disorder", "stocking", "stocK", "stock\x00"} {
		if ConceptAlternatives(term) != nil {
			t.Fatal("expanded non-vocabulary input")
		}
	}
}
