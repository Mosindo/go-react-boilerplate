package main

import (
	"context"
	"errors"
	"log"
	"time"

	"example.com/api/internal/features/auth"
	"example.com/api/internal/features/chat"
	"example.com/api/internal/features/discovery"
	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/photos"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/features/safety"
	"example.com/api/internal/platform/config"
	platformhandlers "example.com/api/internal/platform/handlers"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/push"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type app struct {
	router *gin.Engine
	hub    *realtime.Hub
	auth   *auth.Service
	// notifications sends phone pushes in the background.
	notifications *notifications.Service
}

// newApp is the composition root: it wires platform services and features.
// mailOverride replaces the configured mailer (tests capture emails with it).
func newApp(cfg config.Config, pool *pgxpool.Pool, mailOverride mailer.Mailer) (*app, error) {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	jwtSecret := []byte(cfg.JWTSecret)
	store, err := storage.NewLocal(cfg.UploadDir)
	if err != nil {
		return nil, err
	}
	signer := media.NewSigner(jwtSecret)

	mail := mailOverride
	switch {
	case mail != nil:
	case cfg.SMTP.Enabled():
		mail = mailer.SMTP{Host: cfg.SMTP.Host, Port: cfg.SMTP.Port, Username: cfg.SMTP.Username, Password: cfg.SMTP.Password, From: cfg.SMTP.From}
	case cfg.IsProduction():
		log.Print("WARNING: SMTP is not configured, password recovery emails will not be delivered")
		mail = mailer.Disabled{}
	default:
		mail = mailer.Log{}
	}

	// Features
	profilesRepo := profiles.NewPGRepository(pool)
	profilesService := profiles.NewService(profilesRepo, signer)

	authRepo := auth.NewPGRepository(pool)

	hub := realtime.NewHub(func(token string) (realtime.Identity, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		claims, err := middleware.Authenticate(ctx, jwtSecret, authRepo.SessionActive, token)
		if err != nil && !errors.Is(err, middleware.ErrInvalidToken) {
			log.Printf(`{"event":"realtime_auth_failed","error":%q}`, err.Error())
			return realtime.Identity{}, realtime.ErrUnavailable
		}
		return realtime.Identity{UserID: claims.UserID, SessionID: claims.SessionID, ExpiresAt: claims.ExpiresAt}, err
	}, func(userID string) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = profilesService.TouchActive(ctx, userID)
	})

	authService := auth.NewService(authRepo, jwtSecret, mail, store, hub)
	var pushSender push.Sender // nil: phone pushes are disabled
	if cfg.Push.Enabled {
		pushSender = push.NewExpo(cfg.Push.Endpoint, cfg.Push.AccessToken)
	}
	notificationsService := notifications.NewService(notifications.NewPGRepository(pool), hub, pushSender)
	photosService := photos.NewService(photos.NewPGRepository(pool), store, signer)
	discoveryService := discovery.NewService(discovery.NewPGRepository(pool), profilesService, notificationsService, hub, discovery.DefaultRanker{})
	chatService := chat.NewService(chat.NewPGRepository(pool), signer, hub, notificationsService, cfg.Push.MessageDelay)
	safetyService := safety.NewService(safety.NewPGRepository(pool), signer, hub)

	// Router
	r := gin.New()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(cfg.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())

	requireUser := middleware.RequireUser(jwtSecret, authRepo.SessionActive)

	// Abuse protection. These limits are generous on purpose: Meetsme never
	// limits likes or messages as a product rule, only to stop bots.
	authLimit := middleware.RateLimitByIP(middleware.NewRateLimiter(20, time.Minute), "auth")
	refreshLimit := middleware.RateLimitByIP(middleware.NewRateLimiter(300, time.Minute), "refresh")
	resetLimit := middleware.RateLimitByIP(middleware.NewRateLimiter(5, 15*time.Minute), "reset")
	writeLimit := middleware.RateLimitByUser(middleware.NewRateLimiter(60, time.Minute), "write")
	// Moving around at will while changing the distance filter would let someone
	// locate a member; nobody genuinely moves more often than this.
	locationLimit := middleware.RateLimitByUser(middleware.NewRateLimiter(10, time.Hour), "location")
	uploadLimit := middleware.RateLimitByUser(middleware.NewRateLimiter(20, 10*time.Minute), "upload")
	swipeLimit := middleware.RateLimitByUser(middleware.NewRateLimiter(120, time.Minute), "swipe")
	// Liking, undoing and liking again notifies the other person each time.
	undoLimit := middleware.RateLimitByUser(middleware.NewRateLimiter(30, time.Hour), "undo")
	messageLimit := middleware.RateLimitByUser(middleware.NewRateLimiter(40, time.Minute), "message")

	r.GET("/health", platformhandlers.NewHealthHandler(pool))
	r.GET("/ws", middleware.RateLimitByIP(middleware.NewRateLimiter(30, time.Minute), "ws"), hub.Handler())
	auth.RegisterRoutes(r, auth.NewHandler(authService), requireUser, authLimit, refreshLimit, resetLimit)
	profiles.RegisterRoutes(r, profiles.NewHandler(profilesService), requireUser, writeLimit, locationLimit)
	photos.RegisterRoutes(r, photos.NewHandler(photosService), requireUser, uploadLimit, writeLimit)
	discovery.RegisterRoutes(r, discovery.NewHandler(discoveryService), requireUser, swipeLimit, undoLimit)
	chat.RegisterRoutes(r, chat.NewHandler(chatService), requireUser, messageLimit)
	safety.RegisterRoutes(r, safety.NewHandler(safetyService), requireUser, writeLimit)
	notifications.RegisterRoutes(r, notifications.NewHandler(notificationsService), requireUser, writeLimit)

	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{"error": "route not found", "code": "not_found"})
	})

	return &app{router: r, hub: hub, auth: authService, notifications: notificationsService}, nil
}
