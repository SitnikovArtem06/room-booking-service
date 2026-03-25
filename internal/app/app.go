package app

import (
	"context"
	"log/slog"
	"net/http"

	authhandler "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/handler"
	authrepository "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/repository"
	authusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/auth/usecase"
	conference "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/conference"
	bookinghandler "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/handler"
	bookingrepository "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/repository"
	bookingusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/booking/usecase"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/config"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/httpmw"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/postgres"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/tx"
	roomhandler "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/room/handler"
	roomrepository "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/room/repository"
	roomusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/room/usecase"
	schedulehandler "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/handler"
	schedulerepository "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/repository"
	scheduleusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/schedule/usecase"
	slothandler "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/handler"
	slotrepository "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/repository"
	slotusecase "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/slot/usecase"
	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	db      *pgxpool.Pool
	handler http.Handler
}

type dependencies struct {
	authMiddleware  *httpmw.Middleware
	authHandler     *authhandler.Handler
	roomHandler     *roomhandler.Handler
	scheduleHandler *schedulehandler.Handler
	slotHandler     *slothandler.Handler
	bookingHandler  *bookinghandler.Handler
}

func New(cfg config.Config) (*App, error) {
	db, err := postgres.InitDb(context.Background())
	if err != nil {
		return nil, err
	}

	deps := newDependencies(db, cfg.JWTSecret, cfg.ConferenceBaseURL)

	return &App{
		db: db,
		handler: httpmw.NewLogging(slog.Default()).Wrap(
			newRouter(
				deps.authMiddleware,
				deps.authHandler,
				deps.roomHandler,
				deps.scheduleHandler,
				deps.slotHandler,
				deps.bookingHandler,
			),
		),
	}, nil
}

func (a *App) Handler() http.Handler {
	return a.handler
}

func (a *App) Close() error {
	if a.db != nil {
		a.db.Close()
	}

	return nil
}

func newDependencies(db *pgxpool.Pool, jwtSecret string, conferenceBaseURL string) dependencies {
	authMiddleware := httpmw.New(jwtSecret)

	authRepository := authrepository.New(db)
	authService := authusecase.New(authRepository, jwtSecret)
	authHandler := authhandler.New(authService)

	roomRepository := roomrepository.New(db)
	roomService := roomusecase.New(roomRepository)
	roomHandler := roomhandler.New(roomService)

	scheduleRepository := schedulerepository.New(db)
	scheduleService := scheduleusecase.New(scheduleRepository)
	scheduleHandler := schedulehandler.New(scheduleService)

	txManager := tx.NewPgxTxManager(db)
	slotRepository := slotrepository.New(txManager)
	slotService := slotusecase.New(slotRepository, txManager)
	slotHandler := slothandler.New(slotService)

	bookingRepository := bookingrepository.New(db)
	bookingService := bookingusecase.New(bookingRepository, conference.NewMock(conferenceBaseURL))
	bookingHandler := bookinghandler.New(bookingService)

	return dependencies{
		authMiddleware:  authMiddleware,
		authHandler:     authHandler,
		roomHandler:     roomHandler,
		scheduleHandler: scheduleHandler,
		slotHandler:     slotHandler,
		bookingHandler:  bookingHandler,
	}
}
