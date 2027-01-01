package domain

import (
	"strconv"
	"strings"
	"testing"
)

const (
	fixtureHeader = "MemoSatchel-notes-v1"
	fixtureRow    = "item_1\t1\t2024-02-29T12:30:00Z\tdecision\tCafé"
)

func TestParseNotes(t *testing.T) {
	for _, ending := range []string{"\n", "\r\n"} {
		for _, end := range []string{"", ending} {
			data := fixtureHeader + ending + fixtureRow + ending + "B-9\t2147483647\t2024-03-01T00:00:00Z\tfact\t Exact text " + end
			got, e := ParseNotes([]byte(data))
			if e != nil || got.Rejected != 0 || len(got.Items) != 2 || got.Items[0] != (Note{ID: "item_1", Revision: 1, Updated: "2024-02-29T12:30:00Z", Kind: "decision", Text: "Café"}) || got.Items[1].Revision != 2147483647 || got.Items[1].Text != " Exact text " {
				t.Fatal("invalid parsing of accepted rows")
			}
		}
	}
}

func TestNotesEnvelope(t *testing.T) {
	var full strings.Builder
	full.WriteString(fixtureHeader)
	for i := range 500 {
		full.WriteString("\n" + strconv.Itoa(i) + "\t1\t2026-01-01T00:00:00Z\tfact\texample")
	}
	if got, e := ParseNotes([]byte(full.String())); e != nil || len(got.Items) != 500 || got.Rejected != 0 {
		t.Fatal("row limit")
	}
	valid := fixtureHeader + "\n" + fixtureRow
	max := fixtureHeader + "\n" + strings.Repeat("x", MaxNotesBytes-len(fixtureHeader)-1)
	if got, e := ParseNotes([]byte(max)); e != nil || got.Rejected != 1 {
		t.Fatal("byte limit")
	}
	for _, tc := range []struct{ name, data string }{
		{"empty", ""}, {"header only", fixtureHeader + "\r\n"}, {"version", "MemoSatchel-notes-v2\n" + fixtureRow}, {"invalid UTF8", valid + "\n\xff"},
		{"too many lines", full.String() + "\n" + fixtureRow}, {"too many bytes", max + "x"},
		{"duplicate", valid + "\n" + fixtureRow}, {"different revisions", valid + "\n" + strings.Replace(fixtureRow, "\t1\t", "\t2\t", 1)}, {"duplicate valid ID on malformed row", valid + "\nitem_1\tincomplete"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, e := ParseNotes([]byte(tc.data))
			if e != ErrInvalid || len(got.Items) != 0 || got.Rejected != 0 {
				t.Fatal("invalid file should fail without partial results")
			}
		})
	}
}

func TestNotesRejectIndividualRows(t *testing.T) {
	for _, tc := range []struct {
		name  string
		index int
		value string
	}{
		{"empty ID", 0, ""}, {"invalid ID", 0, "../id"}, {"sensitive ID", 0, "sk-" + strings.Repeat("x", 18)},
		{"zero", 1, "0"}, {"negative", 1, "-1"}, {"leading zero", 1, "01"}, {"explicit sign", 1, "+1"}, {"overflow", 1, "2147483648"},
		{"impossible date", 2, "2025-02-29T12:30:00Z"}, {"offset", 2, "2024-02-29T12:30:00+00:00"}, {"fraction", 2, "2024-02-29T12:30:00.0Z"},
		{"unknown kind", 3, "admin"}, {"blank", 4, " "}, {"sensitive", 4, "password=synthetic"}, {"extra column", 4, "a\tb"},
		{"control", 4, "a\u0085b"}, {"trailing CR", 4, "a\r"}, {"too long", 4, strings.Repeat("é", 2001)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := strings.Split(fixtureRow, "\t")
			f[0] = "invalid"
			f[tc.index] = tc.value
			got, e := ParseNotes([]byte(fixtureHeader + "\n" + fixtureRow + "\n" + strings.Join(f, "\t")))
			if e != nil || len(got.Items) != 1 || got.Rejected != 1 || got.Items[0].ID != "item_1" {
				t.Fatal("row rejection")
			}
		})
	}
}
