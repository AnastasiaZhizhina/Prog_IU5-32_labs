package main

import (
	"fmt"
	"sort"
	"time"
)

// Minute stores the time as minutes since midnight for a case within one day.
type Minute int

func parseMinute(input string) (Minute, error) {
	const layout = "15:04"
	clock, err := time.Parse(layout, input)
	if err != nil || clock.Format(layout) != input {
		return 0, fmt.Errorf("введите время в формате ЧЧ:ММ, например 18:07")
	}
	return Minute(clock.Hour()*60 + clock.Minute()), nil
}

func (minute Minute) String() string {
	return fmt.Sprintf("%02d:%02d", minute/60, minute%60)
}

type Place int

const (
	archive Place = iota
	lab
	lobby
)

var placeNames = [...]string{"архив", "лаборатория", "вестибюль"}

func (place Place) String() string {
	return placeNames[place]
}

// Each cell is the shortest walking time from the row to the column.
var walkingMinutes = [...][len(placeNames)]int{
	{0, 6, 4},
	{6, 0, 3},
	{4, 3, 0},
}

type Statement struct {
	ID      int
	Witness string
	Person  string
	Place   Place
	At      Minute
}

type Contradiction struct {
	Earlier  Statement
	Later    Statement
	Elapsed  int
	Required int
}

func chronological(statements []Statement) []Statement {
	// Copy before sorting so the caller keeps the original order of the records.
	ordered := append([]Statement(nil), statements...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].At < ordered[j].At
	})
	return ordered
}

func findContradictions(statements []Statement) []Contradiction {
	previous := make(map[string]Statement)
	var conflicts []Contradiction

	// The map remembers the previous sighting of each person independently.
	for _, current := range chronological(statements) {
		earlier, found := previous[current.Person]
		if found {
			elapsed := int(current.At - earlier.At)
			required := walkingMinutes[earlier.Place][current.Place]
			if elapsed < required {
				conflicts = append(conflicts, Contradiction{earlier, current, elapsed, required})
			}
		}
		previous[current.Person] = current
	}
	return conflicts
}
