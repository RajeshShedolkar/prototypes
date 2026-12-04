package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"airline-checkin/airline"

	"github.com/charmbracelet/log"
	// "math/rand"
)

func book(user *airline.User) (*airline.Seat, error) {
	if user == nil {
		return nil, errors.New("user cannot be nil")
	}

	db := airline.DB()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var seat airline.Seat
	err = tx.QueryRow(
		"SELECT id, name, trip_id FROM seats WHERE user_id IS NULL ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED",
	).Scan(&seat.ID, &seat.Name, &seat.TripID)
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(
		"UPDATE seats SET user_id = ? WHERE id = ?",
		user.ID,
		seat.ID,
	); err != nil {
		return &seat, err
	}

	if err := tx.Commit(); err != nil {
		return &seat, err
	}

	seat.UserID = &user.ID
	return &seat, nil
}

func main() {
	start := time.Now()
	defer func() {
		log.Infof("Total time taken: %s", time.Since(start))
	}()

	airline.Reset()
	log.SetLevel(log.DebugLevel)

	users := airline.Users()

	log.Debugf("simulating %d users", len(users))

	var wg sync.WaitGroup
	wg.Add(len(users))

	for ix := range users {
		//sleepTime := time.Duration(rand.Intn(2000)) * time.Millisecond
		go func(user *airline.User) {
			defer wg.Done()
			//time.Sleep(sleepTime)
			seat, err := book(user)

			if err != nil {
				if seat != nil {
					log.Errorf("We could not assign the seat %s to %s", seat.Name, user.Name)
				} else {
					log.Errorf("We could not assign a seat to %s", user.Name)
				}
				log.Error(err)
			} else if seat == nil {
				log.Warnf("No seat was assigned to %s", user.Name)
			} else {
				log.Infof("We assigned the seat %s to %s", seat.Name, user.Name)
			}
		}(users[ix])
	}

	wg.Wait()

	printSeatMap()
}

func fetchSeats() ([]airline.Seat, error) {
	db := airline.DB()
	rows, err := db.Query("SELECT id, name, trip_id, user_id FROM seats ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var seats []airline.Seat
	for rows.Next() {
		var seat airline.Seat
		if err := rows.Scan(&seat.ID, &seat.Name, &seat.TripID, &seat.UserID); err != nil {
			return nil, err
		}
		seats = append(seats, seat)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return seats, nil
}

func renderSeatMap(seats []airline.Seat) string {
	if len(seats) == 0 {
		return "No seats found.\n"
	}

	grid := make(map[string]map[int]bool)
	maxRow := 0
	bookedCount := 0

	for _, seat := range seats {
		parts := strings.SplitN(seat.Name, "-", 2)
		if len(parts) != 2 {
			continue
		}
		rowNum, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		col := parts[1]
		if grid[col] == nil {
			grid[col] = make(map[int]bool)
		}
		booked := seat.UserID != nil
		grid[col][rowNum] = booked
		if booked {
			bookedCount++
		}
		if rowNum > maxRow {
			maxRow = rowNum
		}
	}

	var b strings.Builder
	b.WriteString("\nSeat Map (Horizontal View):\n")
	b.WriteString("Row: ")
	for r := 1; r <= maxRow; r++ {
		fmt.Fprintf(&b, " %2d ", r)
	}
	b.WriteByte('\n')

	seatCols := []string{"F", "E", "D", "C", "B", "A"}
	for _, col := range seatCols {
		fmt.Fprintf(&b, "  %s  ", col)
		for r := 1; r <= maxRow; r++ {
			if grid[col][r] {
				b.WriteString(" [x]")
			} else {
				b.WriteString(" [ ]")
			}
		}
		b.WriteByte('\n')

		if col == "D" {
			aisleWidth := maxRow * 4
			label := " --- aisle "
			if aisleWidth > len(label) {
				b.WriteString("     ")
				b.WriteString(label)
				b.WriteString(strings.Repeat("-", aisleWidth-len(label)))
				b.WriteByte('\n')
			}
		}
	}

	fmt.Fprintf(&b, "\nBooked: %d / %d  ([x] = booked, [ ] = available)\n", bookedCount, len(seats))
	return b.String()
}

func printSeatMap() {
	seats, err := fetchSeats()
	if err != nil {
		log.Errorf("Failed to load seat map: %v", err)
		return
	}
	fmt.Print(renderSeatMap(seats))
}