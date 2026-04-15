package repositories

import (
	"database/sql"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/maulanashalihin/laju-go/app/models"
)

var (
	ErrSupplierNotFound = errors.New("supplier not found")
)

type SupplierRepository struct {
	db   *sql.DB
	psql squirrel.StatementBuilderType
}

func NewSupplierRepository(db *sql.DB) *SupplierRepository {
	return &SupplierRepository{
		db:   db,
		psql: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question),
	}
}

func (r *SupplierRepository) ListSuppliers(limit int, offset int) ([]models.SupplierListItem, error) {
	q, args, err := r.psql.
		Select("id", "name", "contact_person", "phone", "email", "created_at").
		From("suppliers").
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

	var results []models.SupplierListItem
	for rows.Next() {
		var s models.SupplierListItem
		if err := rows.Scan(&s.ID, &s.Name, &s.ContactPerson, &s.Phone, &s.Email, &s.CreatedAt); err != nil {
			return nil, err
		}
		results = append(results, s)
	}

	return results, nil
}

func (r *SupplierRepository) SearchSuppliers(query string, limit int) ([]models.SupplierListItem, error) {
	q, args, err := r.psql.
		Select("id", "name", "contact_person", "phone", "email", "created_at").
		From("suppliers").
		Where(squirrel.Or{
			squirrel.Like{"name": "%" + query + "%"},
			squirrel.Like{"contact_person": "%" + query + "%"},
			squirrel.Like{"email": "%" + query + "%"},
			squirrel.Like{"phone": "%" + query + "%"},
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

	var results []models.SupplierListItem
	for rows.Next() {
		var s models.SupplierListItem
		if err := rows.Scan(&s.ID, &s.Name, &s.ContactPerson, &s.Phone, &s.Email, &s.CreatedAt); err != nil {
			return nil, err
		}
		results = append(results, s)
	}

	return results, nil
}

func (r *SupplierRepository) GetSupplierByID(id int64) (*models.Supplier, error) {
	query, args, err := r.psql.
		Select("id", "name", "contact_person", "phone", "email", "address", "payment_terms", "created_at", "updated_at").
		From("suppliers").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, err
	}

	supplier := &models.Supplier{}
	err = r.db.QueryRow(query, args...).Scan(
		&supplier.ID, &supplier.Name, &supplier.ContactPerson, &supplier.Phone, &supplier.Email,
		&supplier.Address, &supplier.PaymentTerms, &supplier.CreatedAt, &supplier.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSupplierNotFound
		}
		return nil, err
	}

	return supplier, nil
}

func (r *SupplierRepository) CreateSupplier(supplier *models.Supplier) error {
	query, args, err := r.psql.
		Insert("suppliers").
		Columns("name", "contact_person", "phone", "email", "address", "payment_terms", "created_at", "updated_at").
		Values(
			supplier.Name, supplier.ContactPerson, supplier.Phone, supplier.Email,
			supplier.Address, supplier.PaymentTerms, time.Now(), time.Now(),
		).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return err
	}

	return r.db.QueryRow(query, args...).Scan(&supplier.ID)
}

func (r *SupplierRepository) UpdateSupplier(supplier *models.Supplier) error {
	query, args, err := r.psql.
		Update("suppliers").
		Set("name", supplier.Name).
		Set("contact_person", supplier.ContactPerson).
		Set("phone", supplier.Phone).
		Set("email", supplier.Email).
		Set("address", supplier.Address).
		Set("payment_terms", supplier.PaymentTerms).
		Set("updated_at", time.Now()).
		Where(squirrel.Eq{"id": supplier.ID}).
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
		return ErrSupplierNotFound
	}

	return nil
}

func (r *SupplierRepository) DeleteSupplier(id int64) error {
	query, args, err := r.psql.
		Delete("suppliers").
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
		return ErrSupplierNotFound
	}

	return nil
}

func (r *SupplierRepository) CountSuppliers() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM suppliers").Scan(&count)
	return count, err
}
