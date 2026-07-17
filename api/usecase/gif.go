package usecase

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/icehtwoo/gogiphy"

	"github.com/sandeeprajli/gif-downloader/domain/dto"
	"github.com/sandeeprajli/gif-downloader/domain/interfaces"
)

// Download directory relative to server working directory
const downloadDir = "./downloads"

type GifUsecase struct {
	gc      *gogiphy.Client
	gifRepo interfaces.GifRepository
}

func NewGifUsecase(gc *gogiphy.Client, gifRepo interfaces.GifRepository) interfaces.GifUsecase {
	return &GifUsecase{
		gc:      gc,
		gifRepo: gifRepo,
	}
}

// DownloadGIFMedia searches for GIFs, downloads them to ./downloads, and stores the path in DB.
func (m *GifUsecase) DownloadGIFMedia(ctx *gin.Context, search string, limit int) (*[]string, error) {
	// Check DB for already-downloaded GIFs matching this search
	gifResp, err := m.gifRepo.GetByName(ctx, search, limit)
	if err != nil {
		return nil, err
	}

	allGifs := make([]string, 0)

	for _, gif := range gifResp {
		allGifs = append(allGifs, gif.URL)
	}

	// If we already have enough from DB, return early
	if len(allGifs) >= limit {
		return &allGifs, nil
	}

	// Ensure download directory exists
	if err := os.MkdirAll(downloadDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create download directory: %w", err)
	}

	// Download remaining GIFs from Giphy API
	remaining := limit - len(allGifs)
	for i := 0; i < remaining; i++ {
		gifData, err := m.gc.Gif.Translate(search)
		if err != nil {
			return nil, fmt.Errorf("giphy API error: %w", err)
		}

		gifURL := gifData.Data.Images.Downsized.URL
		if gifURL == "" {
			return nil, fmt.Errorf("no downsized GIF URL returned from Giphy for '%s'", search)
		}

		// Download the GIF
		resp, err := http.Get(gifURL)
		if err != nil {
			return nil, fmt.Errorf("failed to download GIF: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("GIF download returned status %d", resp.StatusCode)
		}

		// Build a safe filename: sanitize search term + gif title
		safeName := sanitizeFilename(search + "-" + gifData.Data.Title)
		fileName := safeName + ".gif"
		filePath := filepath.Join(downloadDir, fileName)

		// Avoid overwriting — append a number if file exists
		filePath = uniquePath(filePath)

		// Create file and write GIF data
		file, err := os.Create(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to create file %s: %w", filePath, err)
		}

		_, err = io.Copy(file, resp.Body)
		file.Close() // close immediately, don't defer in loop
		if err != nil {
			os.Remove(filePath)
			return nil, fmt.Errorf("failed to write GIF data: %w", err)
		}

		// Store in database with the local file path
		gifRecord := dto.Gif{
			Name: search,
			URL:  filePath,
		}

		_, err = m.gifRepo.Create(ctx, gifRecord)
		if err != nil {
			return nil, fmt.Errorf("failed to save GIF record to DB: %w", err)
		}

		allGifs = append(allGifs, filePath)
	}

	return &allGifs, nil
}

// sanitizeFilename removes characters that are unsafe for filenames.
func sanitizeFilename(name string) string {
	replacer := strings.NewReplacer(
		"/", "_", "\\", "_", ":", "_", "*", "_",
		"?", "_", "\"", "_", "<", "_", ">", "_",
		"|", "_", " ", "_",
	)
	name = replacer.Replace(name)

	// Trim to a reasonable length
	if len(name) > 100 {
		name = name[:100]
	}
	return name
}

// uniquePath appends _1, _2, etc. if the file already exists.
func uniquePath(path string) string {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path
	}

	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)

	for i := 1; ; i++ {
		newPath := fmt.Sprintf("%s_%d%s", base, i, ext)
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newPath
		}
	}
}
