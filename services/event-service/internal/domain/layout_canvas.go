package domain

import "encoding/json"

// CanvasData mirrors the seatmap/zone-map canvas JSON shape organizers
// author client-side (01-backend-enhance.md Item 3d). event_layouts.data
// stays opaque bytes in storage — this type exists only for application-
// layer validation (SetLayoutUseCase) and for extracting SEAT-mode seats
// at finalize time (FinalizeLayoutUseCase), never as the DB schema itself.
type CanvasData struct {
	Canvas   CanvasMeta      `json:"canvas"`
	Legends  []CanvasLegend  `json:"legends"`
	Sections []CanvasSection `json:"sections"`
}

type CanvasMeta struct {
	Width              float64 `json:"width"`
	Height             float64 `json:"height"`
	BackgroundImageURL string  `json:"background_image_url"`
	BackgroundOpacity  float64 `json:"background_opacity"`
}

type CanvasLegend struct {
	ID     string    `json:"id"`
	Type   string    `json:"type"`
	Label  string    `json:"label"`
	Points []float64 `json:"points"`
}

type SectionMode string

const (
	SectionModeSeat SectionMode = "SEAT"
	SectionModeZone SectionMode = "ZONE"
)

type CanvasSection struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	TicketTypeID string       `json:"ticket_type_id"`
	Color        string       `json:"color"`
	ShapeType    string       `json:"shape_type"`
	Points       []float64    `json:"points"`
	Mode         SectionMode  `json:"mode"`
	Seats        []CanvasSeat `json:"seats"`
}

type CanvasSeat struct {
	ID       string  `json:"id"`
	SeatCode string  `json:"seat_code"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
}

// ParseCanvasData is tolerant of empty/placeholder data ({} or empty
// bytes) — a freshly-created layout with no sections yet is valid input,
// not a parse error.
func ParseCanvasData(data []byte) (*CanvasData, error) {
	var c CanvasData
	if len(data) == 0 {
		return &c, nil
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// ValidateAgainstTicketTypes checks every section's ticket_type_id
// references a real ticket type on the event, and that SEAT-mode sections
// declare at least one seat — called by SetLayoutUseCase before
// persisting (data itself stays stored as opaque bytes unchanged).
func (c *CanvasData) ValidateAgainstTicketTypes(validTicketTypeIDs map[string]bool) error {
	for _, s := range c.Sections {
		if s.TicketTypeID != "" && !validTicketTypeIDs[s.TicketTypeID] {
			return ErrTicketTypeNotFound
		}
		if s.Mode != SectionModeSeat && s.Mode != SectionModeZone {
			return ErrInvalidSectionMode
		}
		if s.Mode == SectionModeSeat && len(s.Seats) == 0 {
			return ErrSeatModeSectionEmpty
		}
	}
	return nil
}

// ExtractSeatModeSeats flattens every SEAT-mode section's seats into the
// per-seat payloads FinalizeLayoutUseCase publishes as EventLayoutFinalized
// events — ZONE-mode sections are skipped entirely (01-backend-enhance.md
// Item 3d's explicit scoping: ZONE stays purely visual).
func (c *CanvasData) ExtractSeatModeSeats() []CanvasSeatWithTicketType {
	var out []CanvasSeatWithTicketType
	for _, s := range c.Sections {
		if s.Mode != SectionModeSeat {
			continue
		}
		for _, seat := range s.Seats {
			out = append(out, CanvasSeatWithTicketType{Seat: seat, TicketTypeID: s.TicketTypeID})
		}
	}
	return out
}

type CanvasSeatWithTicketType struct {
	Seat         CanvasSeat
	TicketTypeID string
}
