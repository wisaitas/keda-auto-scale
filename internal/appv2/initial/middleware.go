package initial

import (
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

var (
	currentRPS   int64
	requestCount int64
)

func init() {
	// Update RPS every second
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for range ticker.C {
			count := atomic.SwapInt64(&requestCount, 0)
			atomic.StoreInt64(&currentRPS, count)
		}
	}()
}

func newMiddleware(app *fiber.App) {
	app.Use(logger.New())
	app.Use(requestPerSecond)
}

func requestPerSecond(c *fiber.Ctx) error {
	atomic.AddInt64(&requestCount, 1)
	return c.Next()
}

func GetCurrentRPS() int64 {
	return atomic.LoadInt64(&currentRPS)
}
