package repositories

import (
	"database/sql"
	"time"

	"github.com/Masterminds/squirrel"
)

type AnalyticsRepository struct {
	db   *sql.DB
	psql squirrel.StatementBuilderType
}

func NewAnalyticsRepository(db *sql.DB) *AnalyticsRepository {
	return &AnalyticsRepository{
		db:   db,
		psql: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question),
	}
}

// DashboardMetrics represents high-level metrics for the dashboard
type DashboardMetrics struct {
	TodayRevenue    int64 `json:"today_revenue"`
	WeeklyRevenue   int64 `json:"weekly_revenue"`
	TotalOrders     int   `json:"total_orders"`
	CustomerCount   int   `json:"customer_count"`
	MonthlyRevenue  int64 `json:"monthly_revenue"`
	PendingOrders   int   `json:"pending_orders"`
	CompletedOrders int   `json:"completed_orders"`
}

// SalesTrendItem represents a single day's sales data
type SalesTrendItem struct {
	Date    string `json:"date"`
	Revenue int64  `json:"revenue"`
	Orders  int    `json:"orders"`
}

// TopProduct represents a best-selling product
type TopProduct struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Type         string `json:"type"` // "frame" or "lens"
	QuantitySold int    `json:"quantity_sold"`
	Revenue      int64  `json:"revenue"`
}

// CustomerRepeatRate represents customer retention metrics
type CustomerRepeatRate struct {
	NewCustomers       int `json:"new_customers"`
	ReturningCustomers int `json:"returning_customers"`
	TotalOrders        int `json:"total_orders"`
}

// GetDashboardMetrics returns key metrics for the dashboard
func (r *AnalyticsRepository) GetDashboardMetrics() (*DashboardMetrics, error) {
	metrics := &DashboardMetrics{}

	// Today's revenue (midnight to now)
	todayStart := time.Now().Truncate(24 * time.Hour)
	var todayRevenue sql.NullInt64
	err := r.db.QueryRow(
		"SELECT COALESCE(SUM(final_total), 0) FROM orders WHERE created_at >= ?",
		todayStart,
	).Scan(&todayRevenue)
	if err != nil {
		return nil, err
	}
	metrics.TodayRevenue = todayRevenue.Int64

	// Weekly revenue (last 7 days)
	weekAgo := time.Now().AddDate(0, 0, -7)
	var weeklyRevenue sql.NullInt64
	err = r.db.QueryRow(
		"SELECT COALESCE(SUM(final_total), 0) FROM orders WHERE created_at >= ?",
		weekAgo,
	).Scan(&weeklyRevenue)
	if err != nil {
		return nil, err
	}
	metrics.WeeklyRevenue = weeklyRevenue.Int64

	// Monthly revenue (last 30 days)
	monthAgo := time.Now().AddDate(0, 0, -30)
	var monthlyRevenue sql.NullInt64
	err = r.db.QueryRow(
		"SELECT COALESCE(SUM(final_total), 0) FROM orders WHERE created_at >= ?",
		monthAgo,
	).Scan(&monthlyRevenue)
	if err != nil {
		return nil, err
	}
	metrics.MonthlyRevenue = monthlyRevenue.Int64

	// Total orders
	var totalOrders sql.NullInt64
	err = r.db.QueryRow("SELECT COUNT(*) FROM orders").Scan(&totalOrders)
	if err != nil {
		return nil, err
	}
	metrics.TotalOrders = int(totalOrders.Int64)

	// Customer count
	var customerCount sql.NullInt64
	err = r.db.QueryRow("SELECT COUNT(*) FROM customers").Scan(&customerCount)
	if err != nil {
		return nil, err
	}
	metrics.CustomerCount = int(customerCount.Int64)

	// Pending orders (lab status = MENUNGGU_LAB or PROSES_LAB)
	var pendingOrders sql.NullInt64
	err = r.db.QueryRow(
		"SELECT COUNT(*) FROM orders WHERE lab_status IN (?, ?)",
		"MENUNGGU_LAB", "PROSES_LAB",
	).Scan(&pendingOrders)
	if err != nil {
		return nil, err
	}
	metrics.PendingOrders = int(pendingOrders.Int64)

	// Completed orders (lab status = SELESAI)
	var completedOrders sql.NullInt64
	err = r.db.QueryRow(
		"SELECT COUNT(*) FROM orders WHERE lab_status = ?",
		"SELESAI",
	).Scan(&completedOrders)
	if err != nil {
		return nil, err
	}
	metrics.CompletedOrders = int(completedOrders.Int64)

	return metrics, nil
}

// GetSalesTrend returns sales data for the last N days
func (r *AnalyticsRepository) GetSalesTrend(days int) ([]SalesTrendItem, error) {
	startDate := time.Now().AddDate(0, 0, -days).Truncate(24 * time.Hour)

	query, args, err := r.psql.
		Select(
			"DATE(created_at) as date",
			"COALESCE(SUM(final_total), 0) as revenue",
			"COUNT(*) as orders",
		).
		From("orders").
		Where("created_at >= ?", startDate).
		GroupBy("DATE(created_at)").
		OrderBy("date ASC").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []SalesTrendItem
	for rows.Next() {
		var item SalesTrendItem
		if err := rows.Scan(&item.Date, &item.Revenue, &item.Orders); err != nil {
			return nil, err
		}
		results = append(results, item)
	}

	// Fill in missing dates with zero values
	return r.fillMissingDates(results, days), nil
}

// fillMissingDates ensures all dates in the range are represented
func (r *AnalyticsRepository) fillMissingDates(data []SalesTrendItem, days int) []SalesTrendItem {
	if len(data) == 0 {
		// Return all zeros
		results := make([]SalesTrendItem, days)
		for i := range results {
			date := time.Now().AddDate(0, 0, -(days - 1 - i)).Format("2006-01-02")
			results[i] = SalesTrendItem{Date: date, Revenue: 0, Orders: 0}
		}
		return results
	}

	// Create a map for quick lookup
	dataMap := make(map[string]SalesTrendItem)
	for _, item := range data {
		dataMap[item.Date] = item
	}

	// Generate all dates
	results := make([]SalesTrendItem, 0, days)
	for i := 0; i < days; i++ {
		date := time.Now().AddDate(0, 0, -(days - 1 - i)).Format("2006-01-02")
		if item, exists := dataMap[date]; exists {
			results = append(results, item)
		} else {
			results = append(results, SalesTrendItem{Date: date, Revenue: 0, Orders: 0})
		}
	}

	return results
}

// GetTopProducts returns the best-selling products
func (r *AnalyticsRepository) GetTopProducts(limit int) ([]TopProduct, error) {
	query, args, err := r.psql.
		Select(
			"oi.item_id",
			"oi.item_name",
			"oi.item_type",
			"SUM(oi.quantity) as quantity_sold",
			"COALESCE(SUM(oi.quantity * oi.price), 0) as revenue",
		).
		From("order_items oi").
		Where("oi.item_id IS NOT NULL").
		GroupBy("oi.item_id, oi.item_name, oi.item_type").
		OrderBy("quantity_sold DESC").
		Limit(uint64(limit)).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []TopProduct
	for rows.Next() {
		var product TopProduct
		var itemID sql.NullInt64
		if err := rows.Scan(&itemID, &product.Name, &product.Type, &product.QuantitySold, &product.Revenue); err != nil {
			return nil, err
		}
		if itemID.Valid {
			product.ID = itemID.Int64
		}
		results = append(results, product)
	}

	return results, nil
}

// GetCustomerRepeatRate returns customer retention metrics
func (r *AnalyticsRepository) GetCustomerRepeatRate() (*CustomerRepeatRate, error) {
	rate := &CustomerRepeatRate{}

	// Total orders
	var totalOrders sql.NullInt64
	err := r.db.QueryRow("SELECT COUNT(*) FROM orders").Scan(&totalOrders)
	if err != nil {
		return nil, err
	}
	rate.TotalOrders = int(totalOrders.Int64)

	// New customers (customers with only 1 order)
	var newCustomers sql.NullInt64
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM (
			SELECT customer_id 
			FROM orders 
			WHERE customer_id IS NOT NULL 
			GROUP BY customer_id 
			HAVING COUNT(*) = 1
		) as new_customers
	`).Scan(&newCustomers)
	if err != nil {
		return nil, err
	}
	rate.NewCustomers = int(newCustomers.Int64)

	// Returning customers (customers with more than 1 order)
	var returningCustomers sql.NullInt64
	err = r.db.QueryRow(`
		SELECT COUNT(*) FROM (
			SELECT customer_id 
			FROM orders 
			WHERE customer_id IS NOT NULL 
			GROUP BY customer_id 
			HAVING COUNT(*) > 1
		) as returning_customers
	`).Scan(&returningCustomers)
	if err != nil {
		return nil, err
	}
	rate.ReturningCustomers = int(returningCustomers.Int64)

	return rate, nil
}
