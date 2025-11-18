package initial

import (
	"bytes"
	"fmt"
	"log"
	"net/http"

	"github.com/caarlos0/env/v11"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/wisaitas/keda-auto-scale/internal/app"
	prometheusx "github.com/wisaitas/keda-auto-scale/pkg/prometheus"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Printf("warning: failed to load .env file: %v", err)
	}

	if err := env.Parse(&app.Config); err != nil {
		log.Fatalf("error parsing config: %v", err)
	}
}

type App struct {
	fiberApp *fiber.App
}

func NewApp() *App {
	fiberApp := fiber.New()

	fiberApp.Use(logger.New())
	fiberApp.Use(prometheusx.New())

	return &App{
		fiberApp: fiberApp,
	}
}

func (i *App) Start() error {
	i.fiberApp.Get("/metrics", func(c *fiber.Ctx) error {
		// Create a registry with all metrics
		registry := prometheus.NewRegistry()
		registry.MustRegister(prometheusx.HTTPRequestsTotal)
		registry.MustRegister(prometheusx.HTTPRequestDuration)
		registry.MustRegister(prometheusx.HTTPRequestsPerMinute)

		// Create handler
		handler := promhttp.HandlerFor(registry, promhttp.HandlerOpts{})

		// Create a buffer to capture the output
		var buf bytes.Buffer

		// Create a mock ResponseWriter
		rw := &responseWriter{
			header: make(http.Header),
			body:   &buf,
		}

		// Create a mock Request
		req, _ := http.NewRequest("GET", "/metrics", nil)

		// Serve the metrics
		handler.ServeHTTP(rw, req)

		// Set content type and send response
		c.Set("Content-Type", rw.Header().Get("Content-Type"))
		return c.Send(buf.Bytes())
	})

	i.fiberApp.Get("/hello-world", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Hello, World!",
		})
	})

	return i.fiberApp.Listen(fmt.Sprintf(":%s", app.Config.Server.Port))
}

func (i *App) Stop() {
	if err := i.fiberApp.Shutdown(); err != nil {
		log.Fatalf("error stopping server: %v", err)
	}

	log.Println("server stopped")
}

// responseWriter adapts http.ResponseWriter for Fiber
type responseWriter struct {
	header http.Header
	body   *bytes.Buffer
	status int
}

func (rw *responseWriter) Header() http.Header {
	return rw.header
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	return rw.body.Write(b)
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.status = statusCode
}
