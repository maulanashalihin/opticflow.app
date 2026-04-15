package services

import (
	"fmt"

	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/repositories"
)

type PatientService struct {
	tenantDBMgr *TenantDBManager
}

func NewPatientService(tenantDBMgr *TenantDBManager) *PatientService {
	return &PatientService{
		tenantDBMgr: tenantDBMgr,
	}
}

func (s *PatientService) getRepo(tenantSlug string) (*repositories.PatientRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewPatientRepository(db), nil
}

func (s *PatientService) SearchPatients(tenantSlug string, query string) ([]models.PatientListItem, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.SearchPatients(query, 50)
}

func (s *PatientService) ListPatients(tenantSlug string, limit int, offset int) ([]models.PatientListItem, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.ListPatients(limit, offset)
}

func (s *PatientService) GetPatientByID(tenantSlug string, id int64) (*models.Customer, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetPatientByID(id)
}

func (s *PatientService) CreatePatient(tenantSlug string, req models.CreatePatientRequest) (*models.Customer, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	patient := &models.Customer{
		Name:    req.Name,
		Email:   req.Email,
		Phone:   req.Phone,
		Address: req.Address,
		Notes:   req.Notes,
	}

	if err := repo.CreatePatient(patient); err != nil {
		return nil, fmt.Errorf("failed to create patient: %w", err)
	}

	return patient, nil
}

func (s *PatientService) UpdatePatient(tenantSlug string, id int64, req models.UpdatePatientRequest) (*models.Customer, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	patient, err := repo.GetPatientByID(id)
	if err != nil {
		return nil, err
	}

	patient.Name = req.Name
	patient.Email = req.Email
	patient.Phone = req.Phone
	patient.Address = req.Address
	patient.Notes = req.Notes

	if err := repo.UpdatePatient(patient); err != nil {
		return nil, fmt.Errorf("failed to update patient: %w", err)
	}

	return patient, nil
}

func (s *PatientService) GetPatientWithHistory(tenantSlug string, id int64) (*models.PatientDetailResponse, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	patient, err := repo.GetPatientByID(id)
	if err != nil {
		return nil, err
	}

	prescriptions, err := repo.GetPatientPrescriptions(id)
	if err != nil {
		return nil, err
	}

	if prescriptions == nil {
		prescriptions = []models.PrescriptionWithOrder{}
	}

	return &models.PatientDetailResponse{
		Patient:       *patient,
		Prescriptions: prescriptions,
	}, nil
}

func (s *PatientService) CreatePrescription(tenantSlug string, customerID int64, req models.CreatePrescriptionRequest) (*models.Prescription, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	pres := &models.Prescription{
		CustomerID: &customerID,
		SPHOD:      req.SPHOD,
		CYLOD:      req.CYLOD,
		AxisOD:     req.AxisOD,
		PDOD:       req.PDOD,
		SPHOS:      req.SPHOS,
		CYLOS:      req.CYLOS,
		AxisOS:     req.AxisOS,
		PDOS:       req.PDOS,
	}

	if err := repo.CreatePrescription(pres); err != nil {
		return nil, fmt.Errorf("failed to create prescription: %w", err)
	}

	return pres, nil
}

func (s *PatientService) EnsureCustomerSchema(tenantSlug string) error {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS customers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT,
		phone TEXT,
		address TEXT,
		notes TEXT,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_customers_name ON customers(name);
	CREATE INDEX IF NOT EXISTS idx_customers_phone ON customers(phone);
	`

	_, err = db.Exec(schema)
	return err
}
