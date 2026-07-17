package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sandeeprajli/gif-downloader/domain/dto"
	"github.com/sandeeprajli/gif-downloader/domain/interfaces"
)

type gifHandler struct {
	gifUsecase interfaces.GifUsecase
}

func NewGifHandler(e *gin.Engine, u interfaces.GifUsecase) {
	handler := gifHandler{
		gifUsecase: u,
	}

	e.POST("/api/v1/gif/search", handler.GifDownloader)
}

// GifDownloader -
func (h *gifHandler) GifDownloader(ctx *gin.Context) {
	req := new(dto.GifSearchRequest)
	if err := ctx.BindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Limit == 0 {
		req.Limit = 1
	}

	url, err := h.gifUsecase.DownloadGIFMedia(ctx, req.Name, req.Limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"gif_url": url})
	return
}
