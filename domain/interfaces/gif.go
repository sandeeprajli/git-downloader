package interfaces

import (
	"github.com/gin-gonic/gin"
	"github.com/sandeeprajli/gif-downloader/domain/dto"
)

// GifUsecase -
type GifUsecase interface {
	DownloadGIFMedia(ctx *gin.Context, name string, limit int) (*[]string, error)
}

// GifRepository -
type GifRepository interface {
	Create(ctx *gin.Context, gif dto.Gif) (*dto.Gif, error)
	GetByName(ctx *gin.Context, id string, limit int) ([]*dto.Gif, error)
}
