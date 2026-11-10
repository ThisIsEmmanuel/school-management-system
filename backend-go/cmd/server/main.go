package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/config"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/db"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/handler"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/middleware"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/repository"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/routes"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/service"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/worker"
)

// main is the only entry point of the application.
// It runs the server and logs the reason if the server stops with an error.
func main() {
	if err := run(); err != nil {
		log.Printf("server stopped: %v", err)
		os.Exit(1)
	}
}

func run() error {
	// 1. Settings --------------------------------------------------------
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// ctx is cancelled when the program receives Ctrl+C or an operating-system shutdown signal.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 2. Database --------------------------------------------------------
	// A database that is not ready yet is logged, not fatal.
	// The worker below keeps checking it, and requests fail with a clear error until it is back.
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if pool == nil {
		return err // only happens when DATABASE_URL itself is invalid
	}
	defer pool.Close()
	if err != nil {
		log.Printf("starting without a database connection: %v", err)
	}

	// 3. Optional start-up tasks (failures are logged and the server keeps running)
	if cfg.RunMigration {
		if err := db.RunMigration(ctx, pool, cfg.MigrationsPath); err != nil {
			log.Printf("migration failed: %v", err)
		}
	}
	if cfg.RunSeed {
		if err := db.RunSeed(ctx, pool, cfg.Admin); err != nil {
			log.Printf("seed failed: %v", err)
		}
	}

	// 4. Repositories: the only layer that talks to the database
	userRepo := repository.NewUserRepository(pool)
	studentRepo := repository.NewStudentRepository(pool)
	classRepo := repository.NewClassRepository(pool)
	attendanceRepo := repository.NewAttendanceRepository(pool)
	gradeRepo := repository.NewGradeRepository(pool)
	timetableRepo := repository.NewTimetableRepository(pool)
	announcementRepo := repository.NewAnnouncementRepository(pool)
	statsRepo := repository.NewStatsRepository(pool)

	// 5. Services: the business rules
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	studentService := service.NewStudentService(studentRepo)
	classService := service.NewClassService(classRepo)
	attendanceService := service.NewAttendanceService(attendanceRepo, studentRepo)
	gradeService := service.NewGradeService(gradeRepo, studentRepo)
	timetableService := service.NewTimetableService(timetableRepo)
	announcementService := service.NewAnnouncementService(announcementRepo)
	statsService := service.NewStatsService(statsRepo)

	// 6. Worker: checks the database in the background
	monitor := worker.NewDBMonitor(pool, 30*time.Second)
	monitor.Start(ctx)

	// 7. Handlers: read the request and write the response
	authHandler := handler.NewAuthHandler(authService)
	studentHandler := handler.NewStudentHandler(studentService)
	classHandler := handler.NewClassHandler(classService)
	attendanceHandler := handler.NewAttendanceHandler(attendanceService)
	gradeHandler := handler.NewGradeHandler(gradeService)
	timetableHandler := handler.NewTimetableHandler(timetableService)
	announcementHandler := handler.NewAnnouncementHandler(announcementService)
	statsHandler := handler.NewStatsHandler(statsService)
	healthHandler := handler.NewHealthHandler(monitor)

	// 8. Router ----------------------------------------------------------
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), middleware.CORS(cfg.AllowedOrigins))
	if err := router.SetTrustedProxies(nil); err != nil {
		log.Printf("could not set trusted proxies: %v", err)
	}

	router.GET("/health", healthHandler.Check)

	auth := middleware.AuthMiddleware(cfg.JWTSecret)
	api := router.Group(cfg.APIBase)
	api.GET("/health", healthHandler.Check)

	routes.RegisterAuthRoutes(api, authHandler, auth)
	routes.RegisterStudentRoutes(api, studentHandler, auth)
	routes.RegisterClassRoutes(api, classHandler, auth)
	routes.RegisterAttendanceRoutes(api, attendanceHandler, auth)
	routes.RegisterGradeRoutes(api, gradeHandler, auth)
	routes.RegisterTimetableRoutes(api, timetableHandler, auth)
	routes.RegisterAnnouncementRoutes(api, announcementHandler, auth)
	routes.RegisterStatsRoutes(api, statsHandler, auth)

	// 9. Start the server in a goroutine --------------------------------
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// The channel has room for one error, so the goroutine never gets stuck sending.
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("server running on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// 10. Wait for a shutdown signal or a server error -------------------
	var runErr error
	select {
	case <-ctx.Done():
		log.Println("shutdown signal received")
	case runErr = <-serverErr:
		log.Printf("server error: %v", runErr)
	}

	// 11. Graceful shutdown: finish current requests, stop the worker, close the database
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("error while shutting down the server: %v", err)
	}

	stop()         // cancels ctx, which tells the worker to stop
	monitor.Wait() // waits until the worker has stopped
	log.Println("server stopped cleanly")

	return runErr
}
