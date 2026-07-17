package repository

import (
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"

	"github.com/sandeeprajli/gif-downloader/domain/dto"
)

// NewGifRepository -
func NewGifRepository(conn *sqlx.DB) *GifRepository {
	return &GifRepository{conn}
}

// GifRepository -
type GifRepository struct {
	conn *sqlx.DB
}

// GetByName -
func (p *GifRepository) GetByName(ctx *gin.Context, name string, limit int) ([]*dto.Gif, error) {
	var gifs []*dto.Gif
	query := "select * from public.gif where name = $1 limit $2"
	rows, err := p.conn.QueryxContext(ctx, query, name, limit)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var r dto.Gif
		if err := rows.StructScan(&r); err != nil {
			return nil, err
		}
		gifs = append(gifs, &r)
	}

	return gifs, nil
}

// Create -
func (p *GifRepository) Create(ctx *gin.Context, gif dto.Gif) (*dto.Gif, error) {
	var gifs *dto.Gif

	query := "insert into public.gif (name, url, rank)" +
		"values ($1, $2, $3)"
	_, err := p.conn.ExecContext(
		ctx,
		query,
		gif.Name,
		gif.URL,
		1,
	)
	if err != nil {
		return nil, errors.Wrap(err, "error saving gif")
	}

	return gifs, nil
}
