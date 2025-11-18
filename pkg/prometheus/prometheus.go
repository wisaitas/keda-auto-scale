package prometheusx

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTPRequestsTotal - Total number of HTTP requests
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	// HTTPRequestDuration - Duration of HTTP requests in seconds
	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint", "status"},
	)

	// HTTPRequestsPerMinute - Current requests per minute (gauge)
	HTTPRequestsPerMinute = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "http_requests_per_minute",
			Help: "Current requests per minute",
		},
	)
)

// PrometheusMiddleware - Middleware to track HTTP metrics
func New() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Process request
		err := c.Next()

		// Calculate duration
		duration := time.Since(start).Seconds()

		// Get status code
		status := strconv.Itoa(c.Response().StatusCode())
		method := c.Method()
		endpoint := c.Route().Path
		if endpoint == "" {
			endpoint = c.Path()
		}

		// Record metrics
		HTTPRequestsTotal.WithLabelValues(method, endpoint, status).Inc()
		HTTPRequestDuration.WithLabelValues(method, endpoint, status).Observe(duration)

		// Calculate RPM (requests per minute)
		HTTPRequestsPerMinute.Inc()
		go func() {
			time.Sleep(time.Minute)
			HTTPRequestsPerMinute.Dec()
		}()

		return err
	}
}
