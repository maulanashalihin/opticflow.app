package repositories

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/maulanashalihin/laju-go/app/models"
)

var (
	ErrFrameNotFound = errors.New("frame not found")
)

// parseImagesJSON parses JSON string to []string, returns empty slice on error
func parseImagesJSON(imagesJSON string) []string {
	if imagesJSON == "" || imagesJSON == "[]" {
		return []string{}
	}
	var images []string
	if err := json.Unmarshal([]byte(imagesJSON), &images); err != nil {
		log.Printf("[FrameRepository] Failed to parse images JSON: %v\n", err)
		return []string{}
	}
	return images
}

// imagesToJSON converts []string to JSON string
func imagesToJSON(images []string) string {
	if len(images) == 0 {
		return "[]"
	}
	data, err := json.Marshal(images)
	if err != nil {
		log.Printf("[FrameRepository] Failed to marshal images: %v\n", err)
		return "[]"
	}
	return string(data)
}

type FrameRepository struct {
	db   *sql.DB
	psql squirrel.StatementBuilderType
}

func NewFrameRepository(db *sql.DB) *FrameRepository {
	return &FrameRepository{
		db:   db,
		psql: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question),
	}
}

func (r *FrameRepository) ListFrames(limit int, offset int) ([]models.FrameListItem, error) {
	q, args, err := r.psql.
		Select("id", "brand", "model", "color", "price", "stock", "images", "created_at").
		From("frames").
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		Offset(uint64(offset)).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.FrameListItem
	for rows.Next() {
		var f models.FrameListItem
		var imagesJSON string
		if err := rows.Scan(&f.ID, &f.Brand, &f.Model, &f.Color, &f.Price, &f.Stock, &imagesJSON, &f.CreatedAt); err != nil {
			return nil, err
		}
		f.Images = parseImagesJSON(imagesJSON)
		results = append(results, f)
	}

	return results, nil
}

func (r *FrameRepository) SearchFrames(query string, limit int) ([]models.FrameListItem, error) {
	q, args, err := r.psql.
		Select("id", "brand", "model", "color", "price", "stock", "images", "created_at").
		From("frames").
		Where(squirrel.Or{
			squirrel.Like{"brand": "%" + query + "%"},
			squirrel.Like{"model": "%" + query + "%"},
			squirrel.Like{"color": "%" + query + "%"},
		}).
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.FrameListItem
	for rows.Next() {
		var f models.FrameListItem
		var imagesJSON string
		if err := rows.Scan(&f.ID, &f.Brand, &f.Model, &f.Color, &f.Price, &f.Stock, &imagesJSON, &f.CreatedAt); err != nil {
			return nil, err
		}
		f.Images = parseImagesJSON(imagesJSON)
		results = append(results, f)
	}

	return results, nil
}

func (r *FrameRepository) GetFrameByID(id int64) (*models.Frame, error) {
	query, args, err := r.psql.
		Select("id", "brand", "model", "color", "price", "stock", "images", "created_at", "updated_at").
		From("frames").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, err
	}

	frame := &models.Frame{}
	var imagesJSON string
	err = r.db.QueryRow(query, args...).Scan(
		&frame.ID, &frame.Brand, &frame.Model, &frame.Color, &frame.Price, &frame.Stock, &imagesJSON, &frame.CreatedAt, &frame.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrFrameNotFound
		}
		return nil, err
	}
	frame.Images = parseImagesJSON(imagesJSON)

	return frame, nil
}

func (r *FrameRepository) CreateFrame(frame *models.Frame) error {
	imagesJSON := imagesToJSON(frame.Images)

	query, args, err := r.psql.
		Insert("frames").
		Columns("brand", "model", "color", "price", "stock", "images", "created_at", "updated_at").
		Values(frame.Brand, frame.Model, frame.Color, frame.Price, frame.Stock, imagesJSON, time.Now(), time.Now()).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return err
	}

	return r.db.QueryRow(query, args...).Scan(&frame.ID)
}

func (r *FrameRepository) UpdateFrame(frame *models.Frame) error {
	imagesJSON := imagesToJSON(frame.Images)

	query, args, err := r.psql.
		Update("frames").
		Set("brand", frame.Brand).
		Set("model", frame.Model).
		Set("color", frame.Color).
		Set("price", frame.Price).
		Set("stock", frame.Stock).
		Set("images", imagesJSON).
		Set("updated_at", time.Now()).
		Where(squirrel.Eq{"id": frame.ID}).
		ToSql()
	if err != nil {
		return err
	}

	result, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrFrameNotFound
	}

	return nil
}

func (r *FrameRepository) DeleteFrame(id int64) error {
	query, args, err := r.psql.
		Delete("frames").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return err
	}

	result, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrFrameNotFound
	}

	return nil
}

func (r *FrameRepository) CountFrames() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM frames").Scan(&count)
	return count, err
}
