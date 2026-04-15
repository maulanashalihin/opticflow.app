package repositories

import (
	"database/sql"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/maulanashalihin/laju-go/app/models"
)

type ReminderRepository struct {
	db   *sql.DB
	psql squirrel.StatementBuilderType
}

func NewReminderRepository(db *sql.DB) *ReminderRepository {
	return &ReminderRepository{
		db:   db,
		psql: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question),
	}
}

// GetContactLensReminders returns customers who purchased contact lenses 3 months ago
func (r *ReminderRepository) GetContactLensReminders() ([]models.ReminderListItem, error) {
	// Contact lens refill reminder: 3 months (90 days) after purchase
	threeMonthsAgo := time.Now().AddDate(0, -3, 0)
	sevenDaysWindow := time.Now().AddDate(0, -3, -7)

	q, args, err := r.psql.
		Select(`
			DISTINCT c.id as customer_id,
			c.name as customer_name,
			c.phone as customer_phone,
			MAX(o.created_at) as last_purchase,
			MAX(o.invoice_no) as invoice_no,
			date('now', '-90 days') as due_date
		`).
		From("orders o").
		InnerJoin("order_items oi ON oi.order_id = o.id").
		InnerJoin("customers c ON c.id = o.customer_id").
		Where(squirrel.Eq{"oi.item_type": "lens"}).
		Where("o.created_at >= ? AND o.created_at <= ?", sevenDaysWindow, threeMonthsAgo).
		GroupBy("c.id, c.name, c.phone").
		OrderBy("last_purchase DESC").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.ReminderListItem
	for rows.Next() {
		var r models.ReminderListItem
		var lastPurchase, invoiceNo sql.NullString
		var dueDate sql.NullString
		if err := rows.Scan(&r.CustomerID, &r.CustomerName, &r.CustomerPhone, &lastPurchase, &invoiceNo, &dueDate); err != nil {
			return nil, err
		}
		r.ReminderType = models.ReminderTypeContactLens
		r.LastPurchase = lastPurchase.String
		r.InvoiceNo = invoiceNo.String
		if dueDate.Valid {
			r.DueDate, _ = time.Parse("2006-01-02", dueDate.String)
		}
		r.DaysUntilDue = daysUntil(r.DueDate)
		r.IsOverdue = r.DaysUntilDue < 0
		results = append(results, r)
	}

	return results, nil
}

// GetPrescriptionReminders returns customers due for prescription check (12 months after last prescription)
func (r *ReminderRepository) GetPrescriptionReminders() ([]models.ReminderListItem, error) {
	// Prescription check reminder: 12 months after last prescription
	twelveMonthsAgo := time.Now().AddDate(-1, 0, 0)
	sevenDaysWindow := time.Now().AddDate(-1, 0, -7)

	q, args, err := r.psql.
		Select(`
			DISTINCT c.id as customer_id,
			c.name as customer_name,
			c.phone as customer_phone,
			MAX(p.created_at) as last_purchase,
			'' as invoice_no,
			date('now', '-365 days') as due_date
		`).
		From("prescriptions p").
		InnerJoin("customers c ON c.id = p.customer_id").
		Where("p.created_at >= ? AND p.created_at <= ?", sevenDaysWindow, twelveMonthsAgo).
		GroupBy("c.id, c.name, c.phone").
		OrderBy("last_purchase DESC").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.ReminderListItem
	for rows.Next() {
		var r models.ReminderListItem
		var lastPurchase, invoiceNo sql.NullString
		var dueDate sql.NullString
		if err := rows.Scan(&r.CustomerID, &r.CustomerName, &r.CustomerPhone, &lastPurchase, &invoiceNo, &dueDate); err != nil {
			return nil, err
		}
		r.ReminderType = models.ReminderTypePrescription
		r.LastPurchase = lastPurchase.String
		r.InvoiceNo = invoiceNo.String
		if dueDate.Valid {
			r.DueDate, _ = time.Parse("2006-01-02", dueDate.String)
		}
		r.DaysUntilDue = daysUntil(r.DueDate)
		r.IsOverdue = r.DaysUntilDue < 0
		results = append(results, r)
	}

	return results, nil
}

// GetWarrantyReminders returns customers due for warranty follow-up (6 months after frame purchase)
func (r *ReminderRepository) GetWarrantyReminders() ([]models.ReminderListItem, error) {
	// Warranty follow-up: 6 months after frame purchase
	sixMonthsAgo := time.Now().AddDate(0, -6, 0)
	sevenDaysWindow := time.Now().AddDate(0, -6, -7)

	q, args, err := r.psql.
		Select(`
			DISTINCT c.id as customer_id,
			c.name as customer_name,
			c.phone as customer_phone,
			MAX(o.created_at) as last_purchase,
			MAX(o.invoice_no) as invoice_no,
			date('now', '-180 days') as due_date
		`).
		From("orders o").
		InnerJoin("order_items oi ON oi.order_id = o.id").
		InnerJoin("customers c ON c.id = o.customer_id").
		Where(squirrel.Eq{"oi.item_type": "frame"}).
		Where("o.created_at >= ? AND o.created_at <= ?", sevenDaysWindow, sixMonthsAgo).
		GroupBy("c.id, c.name, c.phone").
		OrderBy("last_purchase DESC").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.ReminderListItem
	for rows.Next() {
		var r models.ReminderListItem
		var lastPurchase, invoiceNo sql.NullString
		var dueDate sql.NullString
		if err := rows.Scan(&r.CustomerID, &r.CustomerName, &r.CustomerPhone, &lastPurchase, &invoiceNo, &dueDate); err != nil {
			return nil, err
		}
		r.ReminderType = models.ReminderTypeWarranty
		r.LastPurchase = lastPurchase.String
		r.InvoiceNo = invoiceNo.String
		if dueDate.Valid {
			r.DueDate, _ = time.Parse("2006-01-02", dueDate.String)
		}
		r.DaysUntilDue = daysUntil(r.DueDate)
		r.IsOverdue = r.DaysUntilDue < 0
		results = append(results, r)
	}

	return results, nil
}

// GetDpReminders returns orders with DP > 0 that are not fully paid after 7 days
func (r *ReminderRepository) GetDpReminders() ([]models.ReminderListItem, error) {
	// DP reminder: 7 days after order with DP > 0 and not fully paid
	sevenDaysAgo := time.Now().AddDate(0, 0, -7)
	fourteenDaysAgo := time.Now().AddDate(0, 0, -14)

	q, args, err := r.psql.
		Select(`
			DISTINCT c.id as customer_id,
			c.name as customer_name,
			c.phone as customer_phone,
			o.created_at as last_purchase,
			o.invoice_no as invoice_no,
			date('now', '-7 days') as due_date
		`).
		From("orders o").
		InnerJoin("customers c ON c.id = o.customer_id").
		Where("o.dp_amount > 0").
		Where("o.payment_status = 'dp'").
		Where("o.created_at >= ? AND o.created_at <= ?", fourteenDaysAgo, sevenDaysAgo).
		OrderBy("o.created_at DESC").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.ReminderListItem
	for rows.Next() {
		var r models.ReminderListItem
		var lastPurchase, invoiceNo sql.NullString
		var dueDate sql.NullString
		if err := rows.Scan(&r.CustomerID, &r.CustomerName, &r.CustomerPhone, &lastPurchase, &invoiceNo, &dueDate); err != nil {
			return nil, err
		}
		r.ReminderType = models.ReminderTypeDpReminder
		r.LastPurchase = lastPurchase.String
		r.InvoiceNo = invoiceNo.String
		if dueDate.Valid {
			r.DueDate, _ = time.Parse("2006-01-02", dueDate.String)
		}
		r.DaysUntilDue = daysUntil(r.DueDate)
		r.IsOverdue = r.DaysUntilDue < 0
		results = append(results, r)
	}

	return results, nil
}

// daysUntil calculates days until a given date (negative if overdue)
func daysUntil(date time.Time) int {
	now := time.Now()
	diff := date.Sub(now)
	return int(diff.Hours() / 24)
}
