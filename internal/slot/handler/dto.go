package slothandler

import slotmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/model"

type slotResponse struct {
	ID     string `json:"id"`
	RoomID string `json:"roomId"`
	Start  string `json:"start"`
	End    string `json:"end"`
}

type listSlotsResponse struct {
	Slots []slotResponse `json:"slots"`
}

func newListSlotsResponse(slots []slotmodel.Slot) listSlotsResponse {
	response := listSlotsResponse{
		Slots: make([]slotResponse, 0, len(slots)),
	}

	for _, slot := range slots {
		response.Slots = append(response.Slots, slotResponse{
			ID:     slot.ID,
			RoomID: slot.RoomID,
			Start:  slot.Start.UTC().Format("2006-01-02T15:04:05Z"),
			End:    slot.End.UTC().Format("2006-01-02T15:04:05Z"),
		})
	}

	return response
}
