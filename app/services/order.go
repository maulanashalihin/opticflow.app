package services

import (
	"fmt"
	"log"

	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/repositories"
)

type OrderService struct {
	tenantDBMgr    *TenantDBManager
	loyaltyService *LoyaltyService
}

func NewOrderService(tenantDBMgr *TenantDBManager, loyaltyService *LoyaltyService) *OrderService {
	return &OrderService{
		tenantDBMgr:    tenantDBMgr,
		loyaltyService: loyaltyService,
	}
}

func (s *OrderService) getRepo(tenantSlug string) (*repositories.OrderRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewOrderRepository(db), nil
}

func (s *OrderService) GetNextInvoiceNumber(tenantSlug string) (string, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return "", err
	}
	return repo.GetNextInvoiceNumber()
}

func (s *OrderService) CreateOrder(tenantSlug string, req models.CreateOrderRequest) (int64, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return 0, err
	}

	invoiceNo, err := repo.GetNextInvoiceNumber()
	if err != nil {
		return 0, fmt.Errorf("failed to generate invoice number: %w", err)
	}

	paymentStatus := req.PaymentType
	if paymentStatus == "" {
		paymentStatus = "lunas"
	}

	labStatus := "MENUNGGU_LAB"

	order := &models.Order{
		InvoiceNo:     invoiceNo,
		CustomerID:    req.CustomerID,
		TotalAmount:   req.Subtotal,
		Discount:      req.Discount,
		FinalTotal:    req.Total,
		DPAmount:      req.DPAmount,
		PaymentStatus: paymentStatus,
		PaymentMethod: req.PaymentMethod,
		LabStatus:     labStatus,
		Notes:         req.Notes,
	}

	if err := repo.CreateOrder(order); err != nil {
		return 0, fmt.Errorf("failed to create order: %w", err)
	}

	var prescriptionID *int64
	if req.Prescription != nil && hasPrescriptionData(req.Prescription) {
		pres := &models.Prescription{
			CustomerID: req.CustomerID,
			SPHOD:      req.Prescription.OD.SPH,
			CYLOD:      req.Prescription.OD.CYL,
			AxisOD:     req.Prescription.OD.Axis,
			PDOD:       req.Prescription.OD.PD,
			SPHOS:      req.Prescription.OS.SPH,
			CYLOS:      req.Prescription.OS.CYL,
			AxisOS:     req.Prescription.OS.Axis,
			PDOS:       req.Prescription.OS.PD,
		}

		if err := repo.CreatePrescription(pres); err != nil {
			log.Printf("[OrderService] Warning: failed to create prescription: %v\n", err)
		} else {
			prescriptionID = &pres.ID
		}
	}

	for _, item := range req.Items {
		orderItem := &models.OrderItem{
			OrderID:        order.ID,
			ItemType:       item.Type,
			ItemID:         item.ID,
			ItemName:       item.Name,
			Variant:        item.Variant,
			Quantity:       item.Quantity,
			Price:          item.Price,
			PrescriptionID: prescriptionID,
		}

		if err := repo.CreateOrderItem(orderItem); err != nil {
			log.Printf("[OrderService] Warning: failed to create order item: %v\n", err)
		}
	}

	if req.CustomerID != nil && paymentStatus == "lunas" {
		if err := s.loyaltyService.AccruePoints(tenantSlug, *req.CustomerID, order.ID, req.Total); err != nil {
			log.Printf("[OrderService] Warning: failed to accrue loyalty points: %v\n", err)
		}
	}

	return order.ID, nil
}

func (s *OrderService) SearchCustomers(tenantSlug string, query string) ([]models.CustomerSearchResult, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.SearchCustomers(query, 10)
}

func (s *OrderService) SearchProducts(tenantSlug string, query string) ([]models.ProductSearchResult, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.SearchProducts(query, 20)
}

func (s *OrderService) GetCustomerByID(tenantSlug string, id int64) (*models.Customer, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetCustomerByID(id)
}

func (s *OrderService) GetOrders(tenantSlug string, paymentStatus, searchQuery string) ([]repositories.OrderDTO, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetOrders(paymentStatus, searchQuery)
}

func hasPrescriptionData(p *models.PrescriptionDTO) bool {
	return p.OD.SPH != "" || p.OD.CYL != "" || p.OD.Axis != "" || p.OD.PD != "" ||
		p.OS.SPH != "" || p.OS.CYL != "" || p.OS.Axis != "" || p.OS.PD != ""
}

func (s *OrderService) EnsureTenantSchema(tenantSlug string) error {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS prescriptions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		customer_id INTEGER,
		sph_od TEXT DEFAULT '',
		cyl_od TEXT DEFAULT '',
		axis_od TEXT DEFAULT '',
		pd_od TEXT DEFAULT '',
		sph_os TEXT DEFAULT '',
		cyl_os TEXT DEFAULT '',
		axis_os TEXT DEFAULT '',
		pd_os TEXT DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err = db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to ensure prescriptions table: %w", err)
	}

	// Add missing columns to orders table if they don't exist
	alterStatements := []string{
		"ALTER TABLE orders ADD COLUMN invoice_no TEXT DEFAULT ''",
		"ALTER TABLE orders ADD COLUMN dp_amount INTEGER DEFAULT 0",
		"ALTER TABLE orders ADD COLUMN payment_status TEXT DEFAULT 'lunas'",
		"ALTER TABLE orders ADD COLUMN lab_status TEXT DEFAULT 'MENUNGGU_LAB'",
	}

	for _, stmt := range alterStatements {
		db.Exec(stmt) // Ignore errors - columns may already exist
	}

	// Add missing columns to order_items table if they don't exist
	itemAlterStatements := []string{
		"ALTER TABLE order_items ADD COLUMN item_type TEXT DEFAULT 'frame'",
		"ALTER TABLE order_items ADD COLUMN item_name TEXT DEFAULT ''",
		"ALTER TABLE order_items ADD COLUMN variant TEXT DEFAULT ''",
		"ALTER TABLE order_items ADD COLUMN prescription_id INTEGER",
	}

	for _, stmt := range itemAlterStatements {
		db.Exec(stmt) // Ignore errors - columns may already exist
	}

	return nil
}
