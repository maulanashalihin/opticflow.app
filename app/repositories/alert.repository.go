package repositories

import (
	"database/sql"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/maulanashalihin/laju-go/app/models"
)

type AlertRepository struct {
	db   *sql.DB
	psql squirrel.StatementBuilderType
}

func NewAlertRepository(db *sql.DB) *AlertRepository {
	return &AlertRepository{
		db:   db,
		psql: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question),
	}
}

func (r *AlertRepository) GetLowStockFrames(threshold int) ([]models.StockAlert, error) {
	q, args, err := r.psql.
		Select("id", "brand", "model", "color", "price", "stock", "created_at").
		From("frames").
		Where("stock <= ?", threshold).
		OrderBy("stock ASC, created_at DESC").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.StockAlert
	for rows.Next() {
		var alert models.StockAlert
		alert.Type = "frame"
		if err := rows.Scan(&alert.ID, &alert.Brand, &alert.Model, &alert.Color, &alert.Price, &alert.Stock, &alert.CreatedAt); err != nil {
			return nil, err
		}
		alert.Name = alert.Brand + " " + alert.Model
		results = append(results, alert)
	}

	return results, nil
}

func (r *AlertRepository) GetLowStockLenses(threshold int) ([]models.StockAlert, error) {
	q, args, err := r.psql.
		Select("lv.id", "l.brand", "l.lens_type", "lv.sph", "lv.cyl", "lv.stock").
		From("lens_variants lv").
		LeftJoin("lenses l ON lv.lens_id = l.id").
		Where("lv.stock <= ?", threshold).
		OrderBy("lv.stock ASC, l.brand ASC").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.StockAlert
	for rows.Next() {
		var alert models.StockAlert
		alert.Type = "lens"
		var sph, cyl float64
		if err := rows.Scan(&alert.ID, &alert.Brand, &alert.Model, &sph, &cyl, &alert.Stock); err != nil {
			return nil, err
		}
		alert.Name = fmt.Sprintf("%s %s (SPH: %.2f, CYL: %.2f)", alert.Brand, alert.Model, sph, cyl)
		results = append(results, alert)
	}

	return results, nil
}

func (r *AlertRepository) GetLowStockCount(frameThreshold, lensThreshold int) (int64, error) {
	var frameCount int64
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM frames WHERE stock <= ?",
		frameThreshold,
	).Scan(&frameCount)
	if err != nil {
		return 0, err
	}

	var lensCount int64
	err = r.db.QueryRow(
		"SELECT COUNT(*) FROM lens_variants WHERE stock <= ?",
		lensThreshold,
	).Scan(&lensCount)
	if err != nil {
		return 0, err
	}

	return frameCount + lensCount, nil
}
