package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestFindContradictions(t *testing.T) {
	cases := []struct {
		name        string
		destination Place
		elapsed     int
		want        int
	}{
		{name: "not enough time", destination: lab, elapsed: 3, want: 1},
		{name: "exact walking time", destination: lab, elapsed: 6},
		{name: "same time at different places", destination: lab, want: 1},
		{name: "same time at the same place", destination: archive},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Give statements out of order and include an unrelated person.
			statements := []Statement{
				{ID: 2, Person: "Илья", Place: tc.destination, At: Minute(1080 + tc.elapsed)},
				{ID: 3, Person: "Маша", Place: lobby, At: 1081},
				{ID: 1, Person: "Илья", Place: archive, At: 1080},
			}
			conflicts := findContradictions(statements)
			if len(conflicts) != tc.want {
				t.Fatalf("got %d conflicts, want %d", len(conflicts), tc.want)
			}
			if tc.want == 1 {
				conflict := conflicts[0]
				if conflict.Earlier.Person != "Илья" || conflict.Later.Person != "Илья" ||
					conflict.Elapsed != tc.elapsed || conflict.Required != 6 {
					t.Errorf("unexpected conflict: %+v", conflict)
				}
			}
			if statements[0].ID != 2 {
				t.Error("checking reordered the original statements")
			}
		})
	}
}

func TestParseMinute(t *testing.T) {
	for _, input := range []string{"9:07", "18:7", "18:60", "24:00", "noon"} {
		if _, err := parseMinute(input); err == nil {
			t.Errorf("parseMinute(%q) accepted invalid time", input)
		}
	}
	minute, err := parseMinute("18:07")
	if err != nil || minute != 1087 || minute.String() != "18:07" {
		t.Errorf("got %v, %v for 18:07", minute, err)
	}
}

func TestDemoScenario(t *testing.T) {
	var output bytes.Buffer
	if err := run(strings.NewReader("1\n3\n2\n2 24:00\n3\n2\n2 18:13\n3\n0\n"), &output); err != nil {
		t.Fatal(err)
	}
	transcript := output.String()
	if !strings.Contains(transcript, "#2  18:10") ||
		!strings.Contains(transcript, "Показание #2: 18:10 → 18:13.") ||
		strings.Count(transcript, "Противоречие — Илья") != 2 ||
		!strings.Contains(transcript, "Противоречий по времени переходов не найдено.") {
		t.Errorf("unexpected demo transcript:\n%s", transcript)
	}
}
