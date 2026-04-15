package repositories

import (
	"database/sql"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/maulanashalihin/laju-go/app/models"
)

var (
	ErrPatientNotFound = errors.New("patient not found")
)

type PatientRepository struct {
	db   *sql.DB
	psql squirrel.StatementBuilderType
}

func NewPatientRepository(db *sql.DB) *PatientRepository {
	return &PatientRepository{
		db:   db,
		psql: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question),
	}
}

func (r *PatientRepository) SearchPatients(query string, limit int) ([]models.PatientListItem, error) {
	q, args, err := r.psql.
		Select("c.id", "c.name", "c.phone", "c.email", "c.address", "c.notes", "c.created_at", "la.tier", "la.points").
		From("customers c").
		LeftJoin("loyalty_accounts la ON c.id = la.customer_id").
		Where(squirrel.Or{
			squirrel.Like{"c.name": "%" + query + "%"},
			squirrel.Like{"c.phone": "%" + query + "%"},
		}).
		OrderBy("c.name").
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

	var results []models.PatientListItem
	for rows.Next() {
		var p models.PatientListItem
		var email, address, notes sql.NullString
		var tier sql.NullString
		var points sql.NullInt64
		if err := rows.Scan(&p.ID, &p.Name, &p.Phone, &email, &address, &notes, &p.CreatedAt, &tier, &points); err != nil {
			return nil, err
		}
		p.Email = email.String
		p.Address = address.String
		p.Notes = notes.String
		if tier.Valid {
			p.LoyaltyTier = &tier.String
		}
		if points.Valid {
			pts := int(points.Int64)
			p.LoyaltyPoints = &pts
		}
		results = append(results, p)
	}

	return results, nil
}

func (r *PatientRepository) ListPatients(limit int, offset int) ([]models.PatientListItem, error) {
	q, args, err := r.psql.
		Select("c.id", "c.name", "c.phone", "c.email", "c.address", "c.notes", "c.created_at", "la.tier", "la.points").
		From("customers c").
		LeftJoin("loyalty_accounts la ON c.id = la.customer_id").
		OrderBy("c.created_at DESC").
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

	var results []models.PatientListItem
	for rows.Next() {
		var p models.PatientListItem
		var email, address, notes sql.NullString
		var tier sql.NullString
		var points sql.NullInt64
		if err := rows.Scan(&p.ID, &p.Name, &p.Phone, &email, &address, &notes, &p.CreatedAt, &tier, &points); err != nil {
			return nil, err
		}
		p.Email = email.String
		p.Address = address.String
		p.Notes = notes.String
		if tier.Valid {
			p.LoyaltyTier = &tier.String
		}
		if points.Valid {
			pts := int(points.Int64)
			p.LoyaltyPoints = &pts
		}
		results = append(results, p)
	}

	return results, nil
}

func (r *PatientRepository) GetPatientByID(id int64) (*models.Customer, error) {
	query, args, err := r.psql.
		Select("id", "name", "email", "phone", "address", "notes", "created_at", "updated_at").
		From("customers").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, err
	}

	patient := &models.Customer{}
	var email, address, notes sql.NullString
	err = r.db.QueryRow(query, args...).Scan(
		&patient.ID, &patient.Name, &email, &patient.Phone,
		&address, &notes, &patient.CreatedAt, &patient.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPatientNotFound
		}
		return nil, err
	}
	patient.Email = email.String
	patient.Address = address.String
	patient.Notes = notes.String

	return patient, nil
}

func (r *PatientRepository) CreatePatient(patient *models.Customer) error {
	query, args, err := r.psql.
		Insert("customers").
		Columns("name", "email", "phone", "address", "notes", "created_at", "updated_at").
		Values(patient.Name, patient.Email, patient.Phone, patient.Address, patient.Notes, time.Now(), time.Now()).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return err
	}

	return r.db.QueryRow(query, args...).Scan(&patient.ID)
}

func (r *PatientRepository) UpdatePatient(patient *models.Customer) error {
	query, args, err := r.psql.
		Update("customers").
		Set("name", patient.Name).
		Set("email", patient.Email).
		Set("phone", patient.Phone).
		Set("address", patient.Address).
		Set("notes", patient.Notes).
		Set("updated_at", time.Now()).
		Where(squirrel.Eq{"id": patient.ID}).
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
		return ErrPatientNotFound
	}

	return nil
}

func (r *PatientRepository) GetPatientPrescriptions(customerID int64) ([]models.PrescriptionWithOrder, error) {
	query, args, err := r.psql.
		Select(
			"p.id", "p.customer_id",
			"p.sph_od", "p.cyl_od", "p.axis_od", "p.pd_od",
			"p.sph_os", "p.cyl_os", "p.axis_os", "p.pd_os",
			"p.created_at",
			"o.invoice_no", "o.id",
		).
		From("prescriptions p").
		LeftJoin("order_items oi ON oi.prescription_id = p.id").
		LeftJoin("orders o ON o.id = oi.order_id").
		Where(squirrel.Eq{"p.customer_id": customerID}).
		GroupBy("p.id, o.invoice_no, o.id").
		OrderBy("p.created_at DESC").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.PrescriptionWithOrder
	for rows.Next() {
		var pw models.PrescriptionWithOrder
		var invoiceNo sql.NullString
		var orderID sql.NullInt64
		if err := rows.Scan(
			&pw.Prescription.ID, &pw.Prescription.CustomerID,
			&pw.Prescription.SPHOD, &pw.Prescription.CYLOD, &pw.Prescription.AxisOD, &pw.Prescription.PDOD,
			&pw.Prescription.SPHOS, &pw.Prescription.CYLOS, &pw.Prescription.AxisOS, &pw.Prescription.PDOS,
			&pw.Prescription.CreatedAt,
			&invoiceNo, &orderID,
		); err != nil {
			return nil, err
		}
		if invoiceNo.Valid {
			pw.InvoiceNo = &invoiceNo.String
		}
		if orderID.Valid {
			pw.OrderID = &orderID.Int64
		}
		results = append(results, pw)
	}

	return results, nil
}

func (r *PatientRepository) CreatePrescription(pres *models.Prescription) error {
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

func (r *PatientRepository) CountPatients() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM customers").Scan(&count)
	return count, err
}
