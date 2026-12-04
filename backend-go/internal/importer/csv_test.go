package importer

import (
	"reflect"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

func TestParse(t *testing.T) {
	cases := []struct {
		name string
		text string
		want [][]string
	}{
		{"comma", "Date,Weight\n2026-11-01,81.3\n", [][]string{{"Date", "Weight"}, {"2026-11-01", "81.3"}}},
		{"semicolon with decimal commas", "Kuupäev;Kaal\r\n01.11.2026;81,3\r\n02.11.2026;81,1\r\n", [][]string{{"Kuupäev", "Kaal"}, {"01.11.2026", "81,3"}, {"02.11.2026", "81,1"}}},
		{"tab", "Date\tSteps\n2026-11-01\t10234\n", [][]string{{"Date", "Steps"}, {"2026-11-01", "10234"}}},
		{"quoted delimiter quote newline", "name,comment\n\"Kükk, kangiga\",\"ütles \"\"hea\"\"\nteine rida\"\n", [][]string{{"name", "comment"}, {"Kükk, kangiga", "ütles \"hea\"\nteine rida"}}},
		{"last line without newline", "a,b\nc,d", [][]string{{"a", "b"}, {"c", "d"}}},
		{"empty", "", [][]string{}},
		{"semicolon with comma in header", "Kuupäev;Kaal, kg\n01.11.2026;81,3\n02.11.2026;81,1\n", [][]string{{"Kuupäev", "Kaal, kg"}, {"01.11.2026", "81,3"}, {"02.11.2026", "81,1"}}},
		{"headerless semicolon", "03.11.2026 07:15;81,35\n04.11.2026 07:20;80,95\n", [][]string{{"03.11.2026 07:15", "81,35"}, {"04.11.2026 07:20", "80,95"}}},
		{"tab with commas", "Kuupäev\tKaal, kg\n01.11.2026\t81,3\n", [][]string{{"Kuupäev", "Kaal, kg"}, {"01.11.2026", "81,3"}}},
		{"quote mid cell", "01.11.2026;81,3;5\" ketas\n02.11.2026;81,1;x\n03.11.2026;80,9;y\n", [][]string{{"01.11.2026", "81,3", "5\" ketas"}, {"02.11.2026", "81,1", "x"}, {"03.11.2026", "80,9", "y"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			decoded := Decode([]byte(c.text))
			got := Parse(decoded)
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %q want %q", got, c.want)
			}
		})
	}
}

func TestDecode(t *testing.T) {
	bom := append([]byte{0xEF, 0xBB, 0xBF}, []byte("Date,Weight\n")...)
	if got := Decode(bom); got != "Date,Weight\n" {
		t.Fatalf("bom: %q", got)
	}
	text := "Kükk;Rinnalt surumine õäöüšž\n"
	encoded, err := charmap.Windows1257.NewEncoder().Bytes([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	if got := Decode(encoded); got != text {
		t.Fatalf("windows-1257: %q", got)
	}
}

func TestGridText(t *testing.T) {
	rows := [][]string{{"", " Kükk  kangiga ", ""}, {"", ""}, {"5", "x"}}
	want := "1: [1] Kükk kangiga\n3: [0] 5 | [1] x"
	if got := GridText(rows); got != want {
		t.Fatalf("got %q", got)
	}
}
