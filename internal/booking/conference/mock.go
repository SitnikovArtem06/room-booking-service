package conference

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	bookingmodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/model"
)

type MockService struct {
	baseURL string
}

func NewMock(baseURL string) *MockService {
	return &MockService{baseURL: strings.TrimRight(baseURL, "/")}
}

func (s *MockService) CreateLink(_ context.Context, slot bookingmodel.SlotSnapshot, userID string) (string, error) {
	link, err := url.JoinPath(s.baseURL, slot.RoomID, slot.ID)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s?user=%s", link, url.QueryEscape(userID)), nil
}
