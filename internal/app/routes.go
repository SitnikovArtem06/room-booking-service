package app

import (
	"net/http"

	authhandler "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/handler"
	bookinghandler "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/handler"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/httpmw"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/httpx"
	roomhandler "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/room/handler"
	schedulehandler "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/handler"
	slothandler "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/handler"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func newRouter(
	authMiddleware *httpmw.Middleware,
	authHandler *authhandler.Handler,
	roomHandler *roomhandler.Handler,
	scheduleHandler *schedulehandler.Handler,
	slotHandler *slothandler.Handler,
	bookingHandler *bookinghandler.Handler,
) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/swagger/", httpSwagger.Handler(
		httpSwagger.PersistAuthorization(true),
	))
	mux.HandleFunc("/_info", withMethod(http.MethodGet, func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}))
	mux.HandleFunc("/register", withMethod(http.MethodPost, authHandler.Register))
	mux.HandleFunc("/login", withMethod(http.MethodPost, authHandler.Login))
	mux.HandleFunc("/dummyLogin", withMethod(http.MethodPost, authHandler.DummyLogin))

	mux.HandleFunc("/rooms/list", withMethod(http.MethodGet, authMiddleware.WithAuth(roomHandler.ListRooms)))
	mux.HandleFunc("/rooms/create", withMethod(http.MethodPost, authMiddleware.WithAuth(authMiddleware.RequireRole("admin", roomHandler.CreateRoom))))
	mux.HandleFunc("POST /rooms/{roomId}/schedule/create", authMiddleware.WithAuth(authMiddleware.RequireRole("admin", scheduleHandler.CreateSchedule)))
	mux.HandleFunc("GET /rooms/{roomId}/slots/list", authMiddleware.WithAuth(slotHandler.ListSlots))

	mux.HandleFunc("/bookings/create", withMethod(http.MethodPost, authMiddleware.WithAuth(authMiddleware.RequireRole("user", bookingHandler.CreateBooking))))
	mux.HandleFunc("/bookings/list", withMethod(http.MethodGet, authMiddleware.WithAuth(authMiddleware.RequireRole("admin", bookingHandler.ListBookings))))
	mux.HandleFunc("/bookings/my", withMethod(http.MethodGet, authMiddleware.WithAuth(authMiddleware.RequireRole("user", bookingHandler.ListMyBookings))))
	mux.HandleFunc("POST /bookings/{bookingId}/cancel", authMiddleware.WithAuth(authMiddleware.RequireRole("user", bookingHandler.CancelBooking)))

	return mux
}

func withMethod(method string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.Header().Set("Allow", method)
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)

			return
		}

		next(w, r)
	}
}
