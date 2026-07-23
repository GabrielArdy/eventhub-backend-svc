package usecase

import (
	"context"
	"encoding/json"

	"github.com/eventhub-id/eventhub-backend/services/ticketing-service/internal/port"
)

// seatMapLayout mirrors the subset of event-service's EventLayout.data
// JSON shape this service needs to materialize its own Seat rows
// (13-seat-reservation-module.md §4.1).
type seatMapLayout struct {
	Rows []struct {
		RowLabel string `json:"row_label"`
		Seats    []struct {
			SeatNumber string `json:"seat_number"`
		} `json:"seats"`
	} `json:"rows"`
}

func parseSeatSeeds(layoutData []byte) ([]port.SeatSeed, error) {
	var layout seatMapLayout
	if err := json.Unmarshal(layoutData, &layout); err != nil {
		return nil, err
	}
	seeds := make([]port.SeatSeed, 0)
	for _, row := range layout.Rows {
		for _, seat := range row.Seats {
			seeds = append(seeds, port.SeatSeed{RowLabel: row.RowLabel, SeatNumber: seat.SeatNumber})
		}
	}
	return seeds, nil
}

// ensureSeatsMaterialized upserts this event's Seat rows from
// event-service's layout JSON — idempotent, safe to call on every
// SEAT_MAP order or seat-map read.
func ensureSeatsMaterialized(ctx context.Context, seats port.SeatRepository, eventID string, layoutData []byte) error {
	seeds, err := parseSeatSeeds(layoutData)
	if err != nil {
		return err
	}
	return seats.EnsureMaterialized(ctx, eventID, seeds)
}
