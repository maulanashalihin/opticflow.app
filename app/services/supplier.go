package services

import (
	"fmt"

	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/repositories"
)

type SupplierService struct {
	tenantDBMgr *TenantDBManager
}

func NewSupplierService(tenantDBMgr *TenantDBManager) *SupplierService {
	return &SupplierService{
		tenantDBMgr: tenantDBMgr,
	}
}

func (s *SupplierService) getSupplierRepo(tenantSlug string) (*repositories.SupplierRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewSupplierRepository(db), nil
}

func (s *SupplierService) ListSuppliers(tenantSlug string, limit int, offset int) ([]models.SupplierListItem, error) {
	repo, err := s.getSupplierRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.ListSuppliers(limit, offset)
}

func (s *SupplierService) SearchSuppliers(tenantSlug string, query string) ([]models.SupplierListItem, error) {
	repo, err := s.getSupplierRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.SearchSuppliers(query, 50)
}

func (s *SupplierService) GetSupplierByID(tenantSlug string, id int64) (*models.Supplier, error) {
	repo, err := s.getSupplierRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetSupplierByID(id)
}

func (s *SupplierService) CreateSupplier(tenantSlug string, req models.CreateSupplierRequest) (*models.Supplier, error) {
	repo, err := s.getSupplierRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	supplier := &models.Supplier{
		Name:          req.Name,
		ContactPerson: req.ContactPerson,
		Phone:         req.Phone,
		Email:         req.Email,
		Address:       req.Address,
		PaymentTerms:  req.PaymentTerms,
	}

	if err := repo.CreateSupplier(supplier); err != nil {
		return nil, fmt.Errorf("failed to create supplier: %w", err)
	}

	return supplier, nil
}

func (s *SupplierService) UpdateSupplier(tenantSlug string, id int64, req models.UpdateSupplierRequest) (*models.Supplier, error) {
	repo, err := s.getSupplierRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	supplier, err := repo.GetSupplierByID(id)
	if err != nil {
		return nil, err
	}

	supplier.Name = req.Name
	supplier.ContactPerson = req.ContactPerson
	supplier.Phone = req.Phone
	supplier.Email = req.Email
	supplier.Address = req.Address
	supplier.PaymentTerms = req.PaymentTerms

	if err := repo.UpdateSupplier(supplier); err != nil {
		return nil, fmt.Errorf("failed to update supplier: %w", err)
	}

	return supplier, nil
}

func (s *SupplierService) DeleteSupplier(tenantSlug string, id int64) error {
	repo, err := s.getSupplierRepo(tenantSlug)
	if err != nil {
		return err
	}
	return repo.DeleteSupplier(id)
}

func (s *SupplierService) EnsureSupplierSchema(tenantSlug string) error {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS suppliers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		contact_person TEXT NOT NULL DEFAULT '',
		phone TEXT NOT NULL DEFAULT '',
		email TEXT NOT NULL DEFAULT '',
		address TEXT NOT NULL DEFAULT '',
		payment_terms TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_suppliers_name ON suppliers(name);
	CREATE INDEX IF NOT EXISTS idx_suppliers_email ON suppliers(email);
	`

	_, err = db.Exec(schema)
	return err
}
