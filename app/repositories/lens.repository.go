package repositories

import (
	"database/sql"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/maulanashalihin/laju-go/app/models"
)

var (
	ErrLensNotFound = errors.New("lens not found")
)

type LensRepository struct {
	db   *sql.DB
	psql squirrel.StatementBuilderType
}

func NewLensRepository(db *sql.DB) *LensRepository {
	return &LensRepository{
		db:   db,
		psql: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question),
	}
}

func (r *LensRepository) ListLenses(limit int, offset int) ([]models.LensListItem, error) {
	q, args, err := r.psql.
		Select("id", "brand", "lens_type", "base_price", "created_at").
		From("lenses").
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

	var results []models.LensListItem
	for rows.Next() {
		var l models.LensListItem
		if err := rows.Scan(&l.ID, &l.Brand, &l.LensType, &l.BasePrice, &l.CreatedAt); err != nil {
			return nil, err
		}
		results = append(results, l)
	}

	return results, nil
}

func (r *LensRepository) SearchLenses(query string, limit int) ([]models.LensListItem, error) {
	q, args, err := r.psql.
		Select("id", "brand", "lens_type", "base_price", "created_at").
		From("lenses").
		Where(squirrel.Or{
			squirrel.Like{"brand": "%" + query + "%"},
			squirrel.Like{"lens_type": "%" + query + "%"},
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

	var results []models.LensListItem
	for rows.Next() {
		var l models.LensListItem
		if err := rows.Scan(&l.ID, &l.Brand, &l.LensType, &l.BasePrice, &l.CreatedAt); err != nil {
			return nil, err
		}
		results = append(results, l)
	}

	return results, nil
}

func (r *LensRepository) GetLensByID(id int64) (*models.Lens, error) {
	query, args, err := r.psql.
		Select("id", "brand", "lens_type", "base_price", "created_at", "updated_at").
		From("lenses").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, err
	}

	lens := &models.Lens{}
	err = r.db.QueryRow(query, args...).Scan(
		&lens.ID, &lens.Brand, &lens.LensType, &lens.BasePrice, &lens.CreatedAt, &lens.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLensNotFound
		}
		return nil, err
	}

	return lens, nil
}

func (r *LensRepository) CreateLens(lens *models.Lens) error {
	query, args, err := r.psql.
		Insert("lenses").
		Columns("brand", "lens_type", "base_price", "created_at", "updated_at").
		Values(lens.Brand, lens.LensType, lens.BasePrice, time.Now(), time.Now()).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return err
	}

	return r.db.QueryRow(query, args...).Scan(&lens.ID)
}

func (r *LensRepository) UpdateLens(lens *models.Lens) error {
	query, args, err := r.psql.
		Update("lenses").
		Set("brand", lens.Brand).
		Set("lens_type", lens.LensType).
		Set("base_price", lens.BasePrice).
		Set("updated_at", time.Now()).
		Where(squirrel.Eq{"id": lens.ID}).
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
		return ErrLensNotFound
	}

	return nil
}

func (r *LensRepository) DeleteLens(id int64) error {
	// Delete variants first
	_, err := r.db.Exec("DELETE FROM lens_variants WHERE lens_id = ?", id)
	if err != nil {
		return err
	}

	query, args, err := r.psql.
		Delete("lenses").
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
		return ErrLensNotFound
	}

	return nil
}

func (r *LensRepository) GetLensVariants(lensID int64) ([]models.LensVariant, error) {
	q, args, err := r.psql.
		Select("id", "lens_id", "sph", "cyl", "stock").
		From("lens_variants").
		Where(squirrel.Eq{"lens_id": lensID}).
		OrderBy("sph ASC, cyl ASC").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.LensVariant
	for rows.Next() {
		var v models.LensVariant
		if err := rows.Scan(&v.ID, &v.LensID, &v.SPH, &v.CYL, &v.Stock); err != nil {
			return nil, err
		}
		results = append(results, v)
	}

	return results, nil
}

func (r *LensRepository) UpsertLensVariant(variant *models.LensVariant) error {
	// Check if variant exists for this lens_id + sph + cyl combination
	var existingID int64
	err := r.db.QueryRow(
		"SELECT id FROM lens_variants WHERE lens_id = ? AND sph = ? AND cyl = ?",
		variant.LensID, variant.SPH, variant.CYL,
	).Scan(&existingID)

	if err == nil {
		// Update existing
		_, err := r.db.Exec(
			"UPDATE lens_variants SET stock = ? WHERE id = ?",
			variant.Stock, existingID,
		)
		return err
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	// Insert new
	query, args, err := r.psql.
		Insert("lens_variants").
		Columns("lens_id", "sph", "cyl", "stock").
		Values(variant.LensID, variant.SPH, variant.CYL, variant.Stock).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return err
	}

	return r.db.QueryRow(query, args...).Scan(&variant.ID)
}

func (r *LensRepository) DeleteLensVariant(id int64) error {
	query, args, err := r.psql.
		Delete("lens_variants").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Exec(query, args...)
	return err
}

func (r *LensRepository) ReplaceLensVariants(lensID int64, variants []models.LensVariant) error {
	// Delete all existing variants for this lens
	_, err := r.db.Exec("DELETE FROM lens_variants WHERE lens_id = ?", lensID)
	if err != nil {
		return err
	}

	// Insert all new variants
	for i := range variants {
		variants[i].LensID = lensID
		query, args, err := r.psql.
			Insert("lens_variants").
			Columns("lens_id", "sph", "cyl", "stock").
			Values(variants[i].LensID, variants[i].SPH, variants[i].CYL, variants[i].Stock).
			Suffix("RETURNING id").
			ToSql()
		if err != nil {
			return err
		}

		if err := r.db.QueryRow(query, args...).Scan(&variants[i].ID); err != nil {
			return err
		}
	}

	return nil
}
