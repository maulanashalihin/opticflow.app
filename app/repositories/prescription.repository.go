package repositories

import (
	"database/sql"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/maulanashalihin/laju-go/app/models"
)

var (
	ErrPrescriptionNotFound = errors.New("prescription not found")
)

type PrescriptionRepository struct {
	db   *sql.DB
	psql squirrel.StatementBuilderType
}

func NewPrescriptionRepository(db *sql.DB) *PrescriptionRepository {
	return &PrescriptionRepository{
		db:   db,
		psql: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question),
	}
}

func (r *PrescriptionRepository) GetPrescriptionHistory(customerID int64) ([]models.Prescription, error) {
	query, args, err := r.psql.
		Select("id", "customer_id", "sph_od", "cyl_od", "axis_od", "pd_od", "sph_os", "cyl_os", "axis_os", "pd_os", "created_at").
		From("prescriptions").
		Where(squirrel.Eq{"customer_id": customerID}).
		OrderBy("created_at DESC").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.Prescription
	for rows.Next() {
		var p models.Prescription
		if err := rows.Scan(
			&p.ID, &p.CustomerID,
			&p.SPHOD, &p.CYLOD, &p.AxisOD, &p.PDOD,
			&p.SPHOS, &p.CYLOS, &p.AxisOS, &p.PDOS,
			&p.CreatedAt,
		); err != nil {
			return nil, err
		}
		results = append(results, p)
	}

	return results, nil
}

func (r *PrescriptionRepository) GetPrescriptionByID(id int64) (*models.Prescription, error) {
	query, args, err := r.psql.
		Select("id", "customer_id", "sph_od", "cyl_od", "axis_od", "pd_od", "sph_os", "cyl_os", "axis_os", "pd_os", "created_at").
		From("prescriptions").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, err
	}

	prescription := &models.Prescription{}
	err = r.db.QueryRow(query, args...).Scan(
		&prescription.ID, &prescription.CustomerID,
		&prescription.SPHOD, &prescription.CYLOD, &prescription.AxisOD, &prescription.PDOD,
		&prescription.SPHOS, &prescription.CYLOS, &prescription.AxisOS, &prescription.PDOS,
		&prescription.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPrescriptionNotFound
		}
		return nil, err
	}

	return prescription, nil
}

func (r *PrescriptionRepository) CreatePrescription(pres *models.Prescription) error {
	query, args, err := r.psql.
		Insert("prescriptions").
		Columns("customer_id", "sph_od", "cyl_od", "axis_od", "pd_od", "sph_os", "cyl_os", "axis_os", "pd_os", "created_at").
		Values(pres.CustomerID, pres.SPHOD, pres.CYLOD, pres.AxisOD, pres.PDOD, pres.SPHOS, pres.CYLOS, pres.AxisOS, pres.PDOS, time.Now()).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return err
	}

	return r.db.QueryRow(query, args...).Scan(&pres.ID)
}

func (r *PrescriptionRepository) UpdatePrescription(pres *models.Prescription) error {
	query, args, err := r.psql.
		Update("prescriptions").
		Set("sph_od", pres.SPHOD).
		Set("cyl_od", pres.CYLOD).
		Set("axis_od", pres.AxisOD).
		Set("pd_od", pres.PDOD).
		Set("sph_os", pres.SPHOS).
		Set("cyl_os", pres.CYLOS).
		Set("axis_os", pres.AxisOS).
		Set("pd_os", pres.PDOS).
		Where(squirrel.Eq{"id": pres.ID}).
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
		return ErrPrescriptionNotFound
	}

	return nil
}
