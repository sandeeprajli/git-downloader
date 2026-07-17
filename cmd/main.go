package main

import (
	"net/http"
	"os"
	"time"

	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"github.com/icehtwoo/gogiphy"

	db "github.com/sandeeprajli/gif-downloader/internal/database"
	"github.com/sandeeprajli/gif-downloader/internal/logging"

	"github.com/sandeeprajli/gif-downloader/api/handler"
	"github.com/sandeeprajli/gif-downloader/api/repository"
	"github.com/sandeeprajli/gif-downloader/api/usecase"
	c "github.com/sandeeprajli/gif-downloader/internal/config"
)

var gc *gogiphy.Client

func main() {
	r := gin.New()

	conf := c.Load()

	// load logger
	newLogger := logging.CreateLogger()
	defer func() {
		_ = newLogger.Sync()
	}()

	conn, err := db.NewConnection(conf)
	if err != nil {
		newLogger.Panic(err.Error())
	}

	// Add a ginzap middleware, which:
	//   - Logs all requests, like a combined access and error log.
	//   - Logs to stdout.
	//   - RFC3339 with UTC time format.
	r.Use(ginzap.Ginzap(newLogger, time.RFC3339, true))

	// Logs all panic to error log
	//   - stack means whether output the stack info.
	r.Use(ginzap.RecoveryWithZap(newLogger, true))

	// Health -
	r.GET("/_health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Ok",
		})
	})

	// gogiphy -
	gc = gogiphy.NewClient(nil, conf.GOGiphyKey, gogiphy.English)

	// gif repo
	gifRepo := repository.NewGifRepository(conn)

	// gif usecase
	mediaUsecase := usecase.NewGifUsecase(gc, gifRepo)
	handler.NewGifHandler(r, mediaUsecase)

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "8000"
	}

	err = r.Run(":" + addr)
	if err != nil {
		return
	}
}
