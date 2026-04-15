package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/maulanashalihin/laju-go/app/models"
)

var (
	ErrOrderNotFound = errors.New("order not found")
)

type OrderRepository struct {
	db   *sql.DB
	psql squirrel.StatementBuilderType
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{
		db:   db,
		psql: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question),
	}
}

func (r *OrderRepository) GetNextInvoiceNumber() (string, error) {
	now := time.Now()
	prefix := fmt.Sprintf("INV-%02d%02d-", now.Year()%100, now.Month())

	var lastNum int
	err := r.db.QueryRow(
		"SELECT COALESCE(MAX(CAST(SUBSTR(invoice_no, 9) AS INTEGER)), 0) FROM orders WHERE invoice_no LIKE ?",
		prefix+"%",
	).Scan(&lastNum)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s%04d", prefix, lastNum+1), nil
}

func (r *OrderRepository) CreateOrder(order *models.Order) error {
	query, args, err := r.psql.
		Insert("orders").
		Columns("invoice_no", "customer_id", "total_amount", "discount", "final_total", "dp_amount", "payment_status", "payment_method", "lab_status", "notes", "created_at", "updated_at").
		Values(order.InvoiceNo, order.CustomerID, order.TotalAmount, order.Discount, order.FinalTotal, order.DPAmount, order.PaymentStatus, order.PaymentMethod, order.LabStatus, order.Notes, time.Now(), time.Now()).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return err
	}

	return r.db.QueryRow(query, args...).Scan(&order.ID)
}

func (r *OrderRepository) CreateOrderItem(item *models.OrderItem) error {
	query, args, err := r.psql.
		Insert("order_items").
		Columns("order_id", "item_type", "item_id", "item_name", "variant", "quantity", "price", "prescription_id").
		Values(item.OrderID, item.ItemType, item.ItemID, item.ItemName, item.Variant, item.Quantity, item.Price, item.PrescriptionID).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return err
	}

	return r.db.QueryRow(query, args...).Scan(&item.ID)
}

func (r *OrderRepository) CreatePrescription(pres *models.Prescription) error {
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

func (r *OrderRepository) UpdateOrderItemsPrescriptionID(orderID, prescriptionID int64) error {
	query, args, err := r.psql.
		Update("order_items").
		Set("prescription_id", prescriptionID).
		Where(squirrel.Eq{"order_id": orderID}).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Exec(query, args...)
	return err
}

func (r *OrderRepository) GetOrderByID(id int64) (*models.Order, error) {
	query, args, err := r.psql.
		Select("id", "invoice_no", "customer_id", "total_amount", "discount", "final_total", "dp_amount", "payment_status", "payment_method", "lab_status", "notes", "created_at", "updated_at").
		From("orders").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, err
	}

	order := &models.Order{}
	var customerID sql.NullInt64
	err = r.db.QueryRow(query, args...).Scan(
		&order.ID, &order.InvoiceNo, &customerID, &order.TotalAmount, &order.Discount,
		&order.FinalTotal, &order.DPAmount, &order.PaymentStatus, &order.PaymentMethod,
		&order.LabStatus, &order.Notes, &order.CreatedAt, &order.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}

	if customerID.Valid {
		order.CustomerID = &customerID.Int64
	}

	return order, nil
}

func (r *OrderRepository) SearchCustomers(query string, limit int) ([]models.CustomerSearchResult, error) {
	q, args, err := r.psql.
		Select("id", "name", "phone", "email").
		From("customers").
		Where(squirrel.Or{
			squirrel.Like{"name": "%" + query + "%"},
			squirrel.Like{"phone": "%" + query + "%"},
		}).
		OrderBy("name").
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

	var results []models.CustomerSearchResult
	for rows.Next() {
		var c models.CustomerSearchResult
		if err := rows.Scan(&c.ID, &c.Name, &c.Phone, &c.Email); err != nil {
			return nil, err
		}
		results = append(results, c)
	}

	return results, nil
}

func (r *OrderRepository) SearchProducts(query string, limit int) ([]models.ProductSearchResult, error) {
	q, args, err := r.psql.
		Select("id", "name", "sku", "price", "stock").
		From("products").
		Where(squirrel.Or{
			squirrel.Like{"name": "%" + query + "%"},
			squirrel.Like{"sku": "%" + query + "%"},
			squirrel.Like{"barcode": "%" + query + "%"},
		}).
		Where(squirrel.Eq{"is_active": 1}).
		OrderBy("name").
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

	var results []models.ProductSearchResult
	for rows.Next() {
		var p models.ProductSearchResult
		if err := rows.Scan(&p.ID, &p.Name, &p.SKU, &p.Price, &p.Stock); err != nil {
			return nil, err
		}
		results = append(results, p)
	}

	return results, nil
}

func (r *OrderRepository) GetCustomerByID(id int64) (*models.Customer, error) {
	query, args, err := r.psql.
		Select("id", "name", "email", "phone", "address", "notes", "created_at", "updated_at").
		From("customers").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, err
	}

	customer := &models.Customer{}
	err = r.db.QueryRow(query, args...).Scan(
		&customer.ID, &customer.Name, &customer.Email, &customer.Phone,
		&customer.Address, &customer.Notes, &customer.CreatedAt, &customer.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}

	return customer, nil
}

func (r *OrderRepository) GetOrderItemsByOrderID(orderID int64) ([]models.OrderItem, error) {
	query, args, err := r.psql.
		Select("id", "order_id", "item_type", "item_id", "item_name", "variant", "quantity", "price", "prescription_id").
		From("order_items").
		Where(squirrel.Eq{"order_id": orderID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.OrderItem
	for rows.Next() {
		var item models.OrderItem
		var prescriptionID sql.NullInt64
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ItemType, &item.ItemID, &item.ItemName, &item.Variant, &item.Quantity, &item.Price, &prescriptionID); err != nil {
			return nil, err
		}
		if prescriptionID.Valid {
			item.PrescriptionID = &prescriptionID.Int64
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *OrderRepository) GetPrescriptionByID(id int64) (*models.Prescription, error) {
	query, args, err := r.psql.
		Select("id", "customer_id", "sph_od", "cyl_od", "axis_od", "pd_od", "sph_os", "cyl_os", "axis_os", "pd_os", "created_at").
		From("prescriptions").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, err
	}

	pres := &models.Prescription{}
	var customerID sql.NullInt64
	err = r.db.QueryRow(query, args...).Scan(
		&pres.ID, &customerID, &pres.SPHOD, &pres.CYLOD, &pres.AxisOD, &pres.PDOD,
		&pres.SPHOS, &pres.CYLOS, &pres.AxisOS, &pres.PDOS, &pres.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}

	if customerID.Valid {
		pres.CustomerID = &customerID.Int64
	}

	return pres, nil
}

type OrderDTO struct {
	ID            int64     `json:"id"`
	InvoiceNo     string    `json:"invoice_no"`
	CustomerName  string    `json:"customer_name"`
	CustomerPhone string    `json:"customer_phone"`
	FinalTotal    int64     `json:"final_total"`
	PaymentStatus string    `json:"payment_status"`
	PaymentMethod string    `json:"payment_method"`
	LabStatus     string    `json:"lab_status"`
	CreatedAt     time.Time `json:"created_at"`
}

func (r *OrderRepository) GetOrders(paymentStatus, searchQuery string) ([]OrderDTO, error) {
	query := r.psql.
		Select(`
			o.id,
			o.invoice_no,
			COALESCE(c.name, 'Pelanggan Umum') as customer_name,
			COALESCE(c.phone, '') as customer_phone,
			o.final_total,
			o.payment_status,
			o.payment_method,
			o.lab_status,
			o.created_at
		`).
		From("orders o").
		LeftJoin("customers c ON o.customer_id = c.id").
		OrderBy("o.created_at DESC")

	if paymentStatus != "" && paymentStatus != "all" {
		query = query.Where("o.payment_status = ?", paymentStatus)
	}

	if searchQuery != "" {
		query = query.Where("o.invoice_no LIKE ? OR c.name LIKE ?", "%"+searchQuery+"%", "%"+searchQuery+"%")
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []OrderDTO
	for rows.Next() {
		var order OrderDTO
		if err := rows.Scan(
			&order.ID, &order.InvoiceNo, &order.CustomerName, &order.CustomerPhone,
			&order.FinalTotal, &order.PaymentStatus, &order.PaymentMethod, &order.LabStatus, &order.CreatedAt,
		); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}

	return orders, nil
}
