package services

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
)

type TrackingService struct {
	masterDB *sql.DB
}

func NewTrackingService(masterDB *sql.DB) *TrackingService {
	return &TrackingService{
		masterDB: masterDB,
	}
}

type TrackingOrderDTO struct {
	ID            int64          `json:"id"`
	InvoiceNo     string         `json:"invoice_no"`
	CustomerName  string         `json:"customer_name"`
	CustomerPhone string         `json:"customer_phone_partial"`
	LabStatus     string         `json:"lab_status"`
	TotalAmount   int64          `json:"total_amount"`
	Discount      int64          `json:"discount"`
	FinalTotal    int64          `json:"final_total"`
	PaymentStatus string         `json:"payment_status"`
	Notes         string         `json:"notes"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	Items         []OrderItemDTO `json:"items"`
}

type OrderItemDTO struct {
	ID       int64  `json:"id"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Variant  string `json:"variant"`
	Quantity int    `json:"quantity"`
	Price    int64  `json:"price"`
}

func (s *TrackingService) GetOrderByInvoiceNo(invoiceNo string) (*TrackingOrderDTO, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question)

	query, args, err := psql.
		Select(
			"o.id",
			"o.invoice_no",
			"o.customer_id",
			"o.total_amount",
			"o.discount",
			"o.final_total",
			"o.payment_status",
			"o.lab_status",
			"o.notes",
			"o.created_at",
			"o.updated_at",
			"c.name as customer_name",
			"c.phone as customer_phone",
		).
		From("orders o").
		LeftJoin("customers c ON o.customer_id = c.id").
		Where(squirrel.Eq{"o.invoice_no": invoiceNo}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	order := &TrackingOrderDTO{}
	var customerID sql.NullInt64
	var customerName, customerPhone string

	err = s.masterDB.QueryRow(query, args...).Scan(
		&order.ID,
		&order.InvoiceNo,
		&customerID,
		&order.TotalAmount,
		&order.Discount,
		&order.FinalTotal,
		&order.PaymentStatus,
		&order.LabStatus,
		&order.Notes,
		&order.CreatedAt,
		&order.UpdatedAt,
		&customerName,
		&customerPhone,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("order not found")
		}
		return nil, fmt.Errorf("failed to fetch order: %w", err)
	}

	order.CustomerName = customerName
	if customerName == "" {
		order.CustomerName = "Pelanggan Umum"
	}

	if customerPhone != "" && len(customerPhone) > 4 {
		order.CustomerPhone = "****" + customerPhone[len(customerPhone)-4:]
	} else if customerPhone != "" {
		order.CustomerPhone = "****"
	} else {
		order.CustomerPhone = "-"
	}

	order.Items, err = s.getOrderItems(order.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch order items: %w", err)
	}

	return order, nil
}

func (s *TrackingService) getOrderItems(orderID int64) ([]OrderItemDTO, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question)

	query, args, err := psql.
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
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	rows, err := s.masterDB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch items: %w", err)
	}
	defer rows.Close()

	var items []OrderItemDTO
	for rows.Next() {
		var item OrderItemDTO
		err := rows.Scan(
			&item.ID,
			&item.Type,
			&item.Name,
			&item.Variant,
			&item.Quantity,
			&item.Price,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan item: %w", err)
		}
		items = append(items, item)
	}

	return items, rows.Err()
}
