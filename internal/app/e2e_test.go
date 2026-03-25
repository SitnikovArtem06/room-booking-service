package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestE2ECreateRoomScheduleAndBooking(t *testing.T) {
	server := newTestServer(t)

	adminToken := dummyLoginToken(t, server, "admin")
	userToken := dummyLoginToken(t, server, "user")

	roomID := createRoom(t, server, adminToken)
	bookingDate := nextFutureDate(time.Now().UTC())

	createSchedule(t, server, adminToken, roomID, []int{isoWeekday(bookingDate)}, "09:00", "10:00")
	slotID := listFirstSlot(t, server, userToken, roomID, bookingDate)
	bookingID, status, conferenceLink := createBooking(t, server, userToken, slotID, true)

	if bookingID == "" {
		t.Fatal("expected booking id to be set")
	}

	if status != "active" {
		t.Fatalf("expected booking status active, got %s", status)
	}

	if conferenceLink == "" {
		t.Fatal("expected conference link to be set")
	}
}

func TestE2ECancelBooking(t *testing.T) {
	server := newTestServer(t)

	adminToken := dummyLoginToken(t, server, "admin")
	userToken := dummyLoginToken(t, server, "user")

	roomID := createRoom(t, server, adminToken)
	bookingDate := nextFutureDate(time.Now().UTC())

	createSchedule(t, server, adminToken, roomID, []int{isoWeekday(bookingDate)}, "09:00", "10:00")
	slotID := listFirstSlot(t, server, userToken, roomID, bookingDate)
	bookingID, _, _ := createBooking(t, server, userToken, slotID, false)
	cancelledStatus := cancelBooking(t, server, userToken, bookingID)

	if cancelledStatus != "cancelled" {
		t.Fatalf("expected cancelled status, got %s", cancelledStatus)
	}
}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set")
	}

	setPostgresEnvFromDSN(t, dsn)

	cleanupTestDatabase(t, dsn)

	application, err := New(config.Config{
		JWTSecret:         "test-secret",
		LogLevel:          "error",
		LogFormat:         "text",
		ConferenceBaseURL: "https://conference.mock.local/meetings",
	})
	if err != nil {
		t.Fatalf("app.New() error = %v", err)
	}
	t.Cleanup(func() {
		if err := application.Close(); err != nil {
			t.Fatalf("application.Close() error = %v", err)
		}
	})

	server := httptest.NewServer(application.Handler())
	t.Cleanup(server.Close)

	return server
}

func cleanupTestDatabase(t *testing.T, dsn string) {
	t.Helper()

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("pgxpool.New() error = %v", err)
	}
	defer pool.Close()

	if _, err := pool.Exec(context.Background(), `
		TRUNCATE TABLE bookings, slots, schedules, rooms, users RESTART IDENTITY CASCADE
	`); err != nil {
		t.Fatalf("truncate test database error = %v; ensure dockerized migrations were applied for the e2e database", err)
	}
}

func dummyLoginToken(t *testing.T, server *httptest.Server, role string) string {
	t.Helper()

	response := struct {
		Token string `json:"token"`
	}{}

	doJSONRequest(t, server, http.MethodPost, "/dummyLogin", "", map[string]any{"role": role}, http.StatusOK, &response)

	if response.Token == "" {
		t.Fatal("expected token")
	}

	return response.Token
}

func createRoom(t *testing.T, server *httptest.Server, token string) string {
	t.Helper()

	response := struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}{}

	doJSONRequest(t, server, http.MethodPost, "/rooms/create", token, map[string]any{
		"name":        "Alpha",
		"description": "Room Alpha",
		"capacity":    6,
	}, http.StatusCreated, &response)

	return response.Room.ID
}

func createSchedule(t *testing.T, server *httptest.Server, token string, roomID string, daysOfWeek []int, startTime string, endTime string) {
	t.Helper()

	doJSONRequest(t, server, http.MethodPost, "/rooms/"+roomID+"/schedule/create", token, map[string]any{
		"daysOfWeek": daysOfWeek,
		"startTime":  startTime,
		"endTime":    endTime,
	}, http.StatusCreated, nil)
}

func listFirstSlot(t *testing.T, server *httptest.Server, token string, roomID string, date time.Time) string {
	t.Helper()

	response := struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}{}

	doJSONRequest(
		t,
		server,
		http.MethodGet,
		"/rooms/"+roomID+"/slots/list?date="+date.Format("2006-01-02"),
		token,
		nil,
		http.StatusOK,
		&response,
	)

	if len(response.Slots) == 0 {
		t.Fatal("expected at least one slot")
	}

	return response.Slots[0].ID
}

func createBooking(t *testing.T, server *httptest.Server, token string, slotID string, createConferenceLink bool) (string, string, string) {
	t.Helper()

	response := struct {
		Booking struct {
			ID             string `json:"id"`
			Status         string `json:"status"`
			ConferenceLink string `json:"conferenceLink"`
		} `json:"booking"`
	}{}

	doJSONRequest(t, server, http.MethodPost, "/bookings/create", token, map[string]any{
		"slotId":               slotID,
		"createConferenceLink": createConferenceLink,
	}, http.StatusCreated, &response)

	return response.Booking.ID, response.Booking.Status, response.Booking.ConferenceLink
}

func cancelBooking(t *testing.T, server *httptest.Server, token string, bookingID string) string {
	t.Helper()

	response := struct {
		Booking struct {
			Status string `json:"status"`
		} `json:"booking"`
	}{}

	doJSONRequest(t, server, http.MethodPost, "/bookings/"+bookingID+"/cancel", token, nil, http.StatusOK, &response)

	return response.Booking.Status
}

func doJSONRequest(t *testing.T, server *httptest.Server, method string, path string, token string, payload any, expectedStatus int, out any) {
	t.Helper()

	var body []byte
	var err error
	if payload != nil {
		body, err = json.Marshal(payload)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}
	}

	req, err := http.NewRequest(method, server.URL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("http.NewRequest() error = %v", err)
	}

	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("http.DefaultClient.Do() error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != expectedStatus {
		t.Fatalf("expected status %d, got %d", expectedStatus, resp.StatusCode)
	}

	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatalf("json decode error = %v", err)
		}
	}
}

func nextFutureDate(now time.Time) time.Time {
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Add(24 * time.Hour)
}

func isoWeekday(date time.Time) int {
	switch date.Weekday() {
	case time.Sunday:
		return 7
	default:
		return int(date.Weekday())
	}
}

func setPostgresEnvFromDSN(t *testing.T, dsn string) {
	t.Helper()

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("pgxpool.ParseConfig() error = %v", err)
	}

	conn := cfg.ConnConfig
	if conn.Host != "" {
		os.Setenv("POSTGRES_HOST", conn.Host)
	}
	if conn.Port != 0 {
		os.Setenv("POSTGRES_PORT", strconv.Itoa(int(conn.Port)))
	}
	if conn.Database != "" {
		os.Setenv("POSTGRES_DB", conn.Database)
	}
	if conn.User != "" {
		os.Setenv("POSTGRES_USER", conn.User)
	}
	if conn.Password != "" {
		os.Setenv("POSTGRES_PASSWORD", conn.Password)
	}
}
