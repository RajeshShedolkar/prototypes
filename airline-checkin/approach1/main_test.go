package main

import (
	"fmt"
	"strings"
	"testing"

	"airline-checkin/airline"
)

func TestRenderSeatMapHorizontal(t *testing.T) {
	var seats []airline.Seat
	cols := []string{"A", "B", "C", "D", "E", "F"}
	id := 1
	for r := 1; r <= 20; r++ {
		for _, c := range cols {
			var uid *int
			if r <= 2 || (r == 3 && c == "A") {
				u := id
				uid = &u
			}
			seats = append(seats, airline.Seat{
				ID:     id,
				Name:   fmt.Sprintf("%d-%s", r, c),
				TripID: 1,
				UserID: uid,
			})
			id++
		}
	}

	out := renderSeatMap(seats)
	if !strings.Contains(out, "Row:   1   2   3") {
		t.Fatalf("missing horizontal row header:\n%s", out)
	}
	if !strings.Contains(out, "Booked: 13 / 120") {
		t.Fatalf("unexpected booked count:\n%s", out)
	}
	if !strings.Contains(out, "--- aisle ---") {
		t.Fatalf("missing aisle separator:\n%s", out)
	}
	t.Log("\n" + out)
}

