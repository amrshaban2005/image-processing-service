package postgres

import (
	"context"
	"errors"

	"image-processing-service/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ImageRepository struct {
	pool *pgxpool.Pool
}

func NewImageRepository(pool *pgxpool.Pool) *ImageRepository {
	return &ImageRepository{pool: pool}
}

func (r *ImageRepository) Create(
	ctx context.Context,
	img domain.Image,
) error {
	query := `
		INSERT INTO images (
			id, user_id, original_image_id,
			filename, storage_path, format,
			width, height, size, cache_key, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err := r.pool.Exec(
		ctx,
		query,
		img.ID,
		img.UserID,
		img.OriginalImageID,
		img.Filename,
		img.StoragePath,
		img.Format,
		img.Width,
		img.Height,
		img.Size,
		img.CacheKey,
		img.CreatedAt,
	)

	return err
}

func (r *ImageRepository) List(
	ctx context.Context,
	userID string,
	limit, offset int,
) ([]domain.Image, error) {

	query := `
        SELECT id, user_id, original_image_id,
               filename, storage_path, format,
               width, height, size, cache_key, created_at
        FROM images
        WHERE user_id = $1
          AND original_image_id IS NULL
        ORDER BY created_at DESC, id DESC
        LIMIT $2 OFFSET $3
    `

	rows, err := r.pool.Query(
		ctx, query, userID, limit, offset,
	)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	images := make([]domain.Image, 0)

	for rows.Next() {
		var img domain.Image

		err := rows.Scan(
			&img.ID,
			&img.UserID,
			&img.OriginalImageID,
			&img.Filename,
			&img.StoragePath,
			&img.Format,
			&img.Width,
			&img.Height,
			&img.Size,
			&img.CacheKey,
			&img.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		images = append(images, img)
	}

	return images, rows.Err()
}

func (r *ImageRepository) GetByID(
	ctx context.Context,
	userID, imageID string,
) (domain.Image, error) {

	query := `
        SELECT id, user_id, original_image_id,
               filename, storage_path, format,
               width, height, size, cache_key, created_at
        FROM images
        WHERE id = $1 AND user_id = $2
    `

	var img domain.Image

	err := r.pool.QueryRow(
		ctx, query, imageID, userID,
	).Scan(
		&img.ID,
		&img.UserID,
		&img.OriginalImageID,
		&img.Filename,
		&img.StoragePath,
		&img.Format,
		&img.Width,
		&img.Height,
		&img.Size,
		&img.CacheKey,
		&img.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Image{}, domain.ErrImageNotFound
	}

	return img, err
}
