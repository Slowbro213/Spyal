package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"spyal/bootstrap"
	"spyal/broadcasting"
	"spyal/core"
	"spyal/db"
	"spyal/game"
	"spyal/handlers"
	"spyal/middleware"
	"spyal/pkg/utils/metrics"
	"spyal/repos"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

//nolint:funlen // a flat, readable list of every route
func Routes(myLogger *zap.Logger, metrics *metrics.Metrics, database *db.DB) http.Handler {
	publicDir := os.Getenv("PUBLIC_DIR")
	viewsDir := os.Getenv("VIEWS_DIR")
	username := os.Getenv("USERNAME")
	password := os.Getenv("PASSWORD")

	userRepo := repos.NewUserRepo(database)
	gameRepo := repos.NewGameRepo(database)
	roundRepo := repos.NewRoundRepo(database)
	wordRepo := repos.NewWordRepo(database)

	engine := game.NewEngine(myLogger, gameRepo, roundRepo, wordRepo)

	hh := handlers.NewHomeHandler(myLogger, gameRepo)
	gh := handlers.NewGameHandler(myLogger, gameRepo, roundRepo, wordRepo)
	rh := handlers.NewRoomHandler(myLogger, engine, roundRepo)
	rnd := handlers.NewRoundHandler(myLogger, engine, wordRepo)
	lh := handlers.NewLogHandler(myLogger)
	seo := handlers.NewSEOHandler()

	uh := handlers.NewUserHandler(myLogger, userRepo)

	router := core.NewRouter()

	router.Get("/public/", http.StripPrefix("/public/", middleware.BrotliStatic(publicDir)).ServeHTTP)

	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		hh.HomePage(w, r)
	})

	router.Get("/login", middleware.GuestMiddleware(http.HandlerFunc(uh.LoginPage)).ServeHTTP)
	router.Post("/login", middleware.GuestMiddleware(http.HandlerFunc(uh.LoginOrRegister)).ServeHTTP)
	router.Post("/logout", middleware.GuestMiddleware(http.HandlerFunc(uh.Logout)).ServeHTTP)

	router.Get("/create", gh.CreateGamePage)
	router.Get("/create/remote", gh.CreateRemoteGamePage)
	router.Get("/create/local", gh.CreateLocalGamePage)
	router.Get("/games", gh.Index)

	router.Post("/create/remote", middleware.AuthMiddleware(http.HandlerFunc(gh.CreateRemoteGame)).ServeHTTP)

	router.Get("/room/", middleware.AuthMiddleware(http.HandlerFunc(rh.Show)).ServeHTTP)
	router.Post("/leave", middleware.AuthMiddleware(http.HandlerFunc(rh.Leave)).ServeHTTP)

	// Round actions. Every one of these is authenticated; the engine decides
	// whether the caller is allowed to take the action.
	router.Post("/game/start", middleware.AuthMiddleware(http.HandlerFunc(rnd.Start)).ServeHTTP)
	router.Post("/game/vote", middleware.AuthMiddleware(http.HandlerFunc(rnd.Vote)).ServeHTTP)
	router.Post("/game/next", middleware.AuthMiddleware(http.HandlerFunc(rnd.Next)).ServeHTTP)

	// Local pass-and-play pulls its words from here instead of shipping the
	// whole library to the browser.
	router.Get("/api/words", rnd.Words)

	router.Get("/views/", http.StripPrefix("/views/", http.FileServer(http.Dir(viewsDir))).ServeHTTP)

	router.Get("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		// #nosec G703 -- publicDir is operator configuration; the filename is a literal.
		http.ServeFile(w, r, filepath.Join(publicDir, "favicon.ico"))
	})

	router.Get("/robots.txt", seo.Robots)
	router.Get("/sitemap.xml", seo.Sitemap)
	router.Get("/site.webmanifest", seo.Manifest)

	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "ok")
	})

	router.Get("/metrics", middleware.UsernamePassword(username, password, promhttp.Handler(), *myLogger).ServeHTTP)

	router.Post("/api/log", lh.LogFrontend)

	eServer := broadcasting.PokedServer{
		Log: myLogger,
	}

	err := bootstrap.InitAll()
	if err != nil {
		myLogger.Error("Error initializing ", zap.Error(err))
		log.Fatalf("Error initializing %v", err)
	}

	router.Get("/poked", eServer.StartWSServer)

	handler := middleware.MinifyGzipMiddleware(router)
	handler = middleware.TrackMetrics(metrics, handler)
	handler = middleware.RateLimitMiddleware(handler)

	return handler
}
