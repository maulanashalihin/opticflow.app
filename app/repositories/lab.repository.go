package repositories

import (
	"database/sql"
	"errors"

	"github.com/Masterminds/squirrel"
	"github.com/maulanashalihin/laju-go/app/models"
)

var (
	ErrLabOrderNotFound = errors.New("lab order not found")
)

type LabRepository struct {
	db   *sql.DB
	psql squirrel.StatementBuilderType
}

func NewLabRepository(db *sql.DB) *LabRepository {
	return &LabRepository{
		db:   db,
		psql: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question),
	}
}

func (r *LabRepository) GetLabOrders(statusFilter, searchQuery string) ([]models.LabOrderDTO, error) {
	query := r.psql.
		Select(
			"o.id",
			"o.invoice_no",
			"o.lab_status",
			"o.total_amount",
			"o.final_total",
			"o.created_at",
			"c.name as customer_name",
			"c.phone as customer_phone",
		).
		From("orders o").
		LeftJoin("customers c ON o.customer_id = c.id").
		OrderBy("o.created_at DESC")

	if statusFilter != "all" && statusFilter != "" {
		query = query.Where(squirrel.Eq{"o.lab_status": statusFilter})
	}

	if searchQuery != "" {
		query = query.Where(squirrel.Or{
			squirrel.Like{"o.invoice_no": "%" + searchQuery + "%"},
			squirrel.Like{"c.name": "%" + searchQuery + "%"},
			squirrel.Like{"c.phone": "%" + searchQuery + "%"},
		})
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

	var orders []models.LabOrderDTO
	for rows.Next() {
		var order models.LabOrderDTO
		var customerName, customerPhone string

		err := rows.Scan(
			&order.ID,
			&order.InvoiceNo,
			&order.LabStatus,
			&order.TotalAmount,
			&order.FinalTotal,
			&order.CreatedAt,
			&customerName,
			&customerPhone,
		)
		if err != nil {
			return nil, err
		}

		order.CustomerName = customerName
		order.CustomerPhone = customerPhone

		orders = append(orders, order)
	}

	return orders, rows.Err()
}

func (r *LabRepository) GetLabOrderDetail(orderID int64) (*models.LabOrderDetailDTO, error) {
	query, args, err := r.psql.
		Select(
			"o.id",
			"o.invoice_no",
			"o.customer_id",
			"o.total_amount",
			"o.discount",
			"o.final_total",
			"o.dp_amount",
			"o.payment_status",
			"o.payment_method",
			"o.lab_status",
			"o.notes",
			"o.created_at",
			"o.updated_at",
			"c.name as customer_name",
			"c.phone as customer_phone",
			"c.email as customer_email",
			"c.address as customer_address",
		).
		From("orders o").
		LeftJoin("customers c ON o.customer_id = c.id").
		Where(squirrel.Eq{"o.id": orderID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	order := &models.LabOrderDetailDTO{}
	var customerID int64
	var customerName, customerPhone, customerEmail, customerAddress string

	err = r.db.QueryRow(query, args...).Scan(
		&order.ID,
		&order.InvoiceNo,
		&customerID,
		&order.TotalAmount,
		&order.Discount,
		&order.FinalTotal,
		&order.DPAmount,
		&order.PaymentStatus,
		&order.PaymentMethod,
		&order.LabStatus,
		&order.Notes,
		&order.CreatedAt,
		&order.UpdatedAt,
		&customerName,
		&customerPhone,
		&customerEmail,
		&customerAddress,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLabOrderNotFound
		}
		return nil, err
	}

	order.CustomerID = customerID
	order.CustomerName = customerName
	order.CustomerPhone = customerPhone
	order.CustomerEmail = customerEmail
	order.CustomerAddress = customerAddress

	order.Items, err = r.GetOrderItems(orderID)
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (r *LabRepository) GetOrderItems(orderID int64) ([]models.OrderItemDTO, error) {
	query, args, err := r.psql.
		Select(
			"id",
			"item_type",
			"item_name",
			"variant",
			"quantity",
			"price",
		).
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

	var items []models.OrderItemDTO
	for rows.Next() {
		var item models.OrderItemDTO
		err := rows.Scan(
			&item.ID,
			&item.Type,
			&item.Name,
			&item.Variant,
			&item.Quantity,
			&item.Price,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *LabRepository) UpdateLabStatus(orderID int64, status string) error {
	query, args, err := r.psql.
		Update("orders").
		Set("lab_status", status).
		Set("updated_at", squirrel.Expr("CURRENT_TIMESTAMP")).
		Where(squirrel.Eq{"id": orderID}).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Exec(query, args...)
	return err
}
