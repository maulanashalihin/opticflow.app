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
	ErrLoyaltyAccountNotFound = errors.New("loyalty account not found")
)

type LoyaltyRepository struct {
	db   *sql.DB
	psql squirrel.StatementBuilderType
}

func NewLoyaltyRepository(db *sql.DB) *LoyaltyRepository {
	return &LoyaltyRepository{
		db:   db,
		psql: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question),
	}
}

func (r *LoyaltyRepository) GetAccountByCustomerID(customerID int64) (*models.LoyaltyAccount, error) {
	query, args, err := r.psql.
		Select("id", "customer_id", "points", "tier", "expires_at", "created_at", "updated_at").
		From("loyalty_accounts").
		Where(squirrel.Eq{"customer_id": customerID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	account := &models.LoyaltyAccount{}
	var expiresAt sql.NullTime
	err = r.db.QueryRow(query, args...).Scan(
		&account.ID, &account.CustomerID, &account.Points, &account.Tier,
		&expiresAt, &account.CreatedAt, &account.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLoyaltyAccountNotFound
		}
		return nil, err
	}

	if expiresAt.Valid {
		account.ExpiresAt = &expiresAt.Time
	}

	return account, nil
}

func (r *LoyaltyRepository) GetAccountWithCustomer(customerID int64) (*models.LoyaltyAccountWithCustomer, error) {
	query, args, err := r.psql.
		Select(
			"la.id", "la.customer_id", "la.points", "la.tier", "la.expires_at", "la.created_at", "la.updated_at",
			"c.name", "c.phone", "c.email",
		).
		From("loyalty_accounts la").
		LeftJoin("customers c ON la.customer_id = c.id").
		Where(squirrel.Eq{"la.customer_id": customerID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	result := &models.LoyaltyAccountWithCustomer{}
	var expiresAt sql.NullTime
	err = r.db.QueryRow(query, args...).Scan(
		&result.ID, &result.CustomerID, &result.Points, &result.Tier,
		&expiresAt, &result.CreatedAt, &result.UpdatedAt,
		&result.CustomerName, &result.CustomerPhone, &result.CustomerEmail,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLoyaltyAccountNotFound
		}
		return nil, err
	}

	if expiresAt.Valid {
		result.ExpiresAt = &expiresAt.Time
	}

	return result, nil
}

func (r *LoyaltyRepository) CreateAccount(account *models.LoyaltyAccount) error {
	query, args, err := r.psql.
		Insert("loyalty_accounts").
		Columns("customer_id", "points", "tier", "expires_at", "created_at", "updated_at").
		Values(account.CustomerID, account.Points, account.Tier, account.ExpiresAt, time.Now(), time.Now()).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return err
	}

	return r.db.QueryRow(query, args...).Scan(&account.ID)
}

// UpdateAccount updates an existing loyalty account
func (r *LoyaltyRepository) UpdateAccount(account *models.LoyaltyAccount) error {
	query, args, err := r.psql.
		Update("loyalty_accounts").
		Set("points", account.Points).
		Set("tier", account.Tier).
		Set("expires_at", account.ExpiresAt).
		Set("updated_at", time.Now()).
		Where(squirrel.Eq{"id": account.ID}).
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
		return ErrLoyaltyAccountNotFound
	}

	return nil
}

func (r *LoyaltyRepository) UpdatePointsAndTier(customerID int64, points int, tier models.LoyaltyTier) error {
	query, args, err := r.psql.
		Update("loyalty_accounts").
		Set("points", points).
		Set("tier", tier).
		Set("updated_at", time.Now()).
		Where(squirrel.Eq{"customer_id": customerID}).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Exec(query, args...)
	return err
}

func (r *LoyaltyRepository) CreateTransaction(tx *models.LoyaltyTransaction) error {
	query, args, err := r.psql.
		Insert("loyalty_transactions").
		Columns("loyalty_account_id", "transaction_type", "points", "balance_after", "reference_type", "reference_id", "notes", "created_at").
		Values(tx.LoyaltyAccountID, tx.TransactionType, tx.Points, tx.BalanceAfter, tx.ReferenceType, tx.ReferenceID, tx.Notes, time.Now()).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return err
	}

	return r.db.QueryRow(query, args...).Scan(&tx.ID)
}

func (r *LoyaltyRepository) GetTransactionsByAccountID(accountID int64, limit int, offset int) ([]models.LoyaltyTransaction, error) {
	query, args, err := r.psql.
		Select("id", "loyalty_account_id", "transaction_type", "points", "balance_after", "reference_type", "reference_id", "notes", "created_at").
		From("loyalty_transactions").
		Where(squirrel.Eq{"loyalty_account_id": accountID}).
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		Offset(uint64(offset)).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []models.LoyaltyTransaction
	for rows.Next() {
		var t models.LoyaltyTransaction
		var referenceType, referenceID sql.NullString
		if err := rows.Scan(
			&t.ID, &t.LoyaltyAccountID, &t.TransactionType, &t.Points,
			&t.BalanceAfter, &referenceType, &referenceID, &t.Notes, &t.CreatedAt,
		); err != nil {
			return nil, err
		}

		if referenceType.Valid {
			t.ReferenceType = &referenceType.String
		}
		if referenceID.Valid {
			id := int64(0)
			fmt.Sscanf(referenceID.String, "%d", &id)
			t.ReferenceID = &id
		}

		transactions = append(transactions, t)
	}

	return transactions, nil
}

func (r *LoyaltyRepository) GetAccountByOrderID(orderID int64) (*models.LoyaltyAccount, error) {
	query, args, err := r.psql.
		Select("la.id", "la.customer_id", "la.points", "la.tier", "la.expires_at", "la.created_at", "la.updated_at").
		From("loyalty_accounts la").
		LeftJoin("orders o ON la.customer_id = o.customer_id").
		Where(squirrel.Eq{"o.id": orderID}).
		ToSql()
	if err != nil {
		return nil, err
	}

	account := &models.LoyaltyAccount{}
	var expiresAt sql.NullTime
	err = r.db.QueryRow(query, args...).Scan(
		&account.ID, &account.CustomerID, &account.Points, &account.Tier,
		&expiresAt, &account.CreatedAt, &account.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLoyaltyAccountNotFound
		}
		return nil, err
	}

	if expiresAt.Valid {
		account.ExpiresAt = &expiresAt.Time
	}

	return account, nil
}

func (r *LoyaltyRepository) GetAllAccounts(limit int, offset int, searchQuery string) ([]models.LoyaltyAccountWithCustomer, error) {
	query := r.psql.
		Select(
			"la.id", "la.customer_id", "la.points", "la.tier", "la.expires_at", "la.created_at", "la.updated_at",
			"c.name", "c.phone", "c.email",
		).
		From("loyalty_accounts la").
		LeftJoin("customers c ON la.customer_id = c.id").
		OrderBy("la.points DESC")

	if searchQuery != "" {
		query = query.Where("c.name LIKE ? OR c.phone LIKE ? OR c.email LIKE ?", "%"+searchQuery+"%", "%"+searchQuery+"%", "%"+searchQuery+"%")
	}

	query = query.Limit(uint64(limit)).Offset(uint64(offset))

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.LoyaltyAccountWithCustomer
	for rows.Next() {
		var result models.LoyaltyAccountWithCustomer
		var expiresAt sql.NullTime
		if err := rows.Scan(
			&result.ID, &result.CustomerID, &result.Points, &result.Tier,
			&expiresAt, &result.CreatedAt, &result.UpdatedAt,
			&result.CustomerName, &result.CustomerPhone, &result.CustomerEmail,
		); err != nil {
			return nil, err
		}

		if expiresAt.Valid {
			result.ExpiresAt = &expiresAt.Time
		}

		results = append(results, result)
	}

	return results, nil
}

func (r *LoyaltyRepository) CountAccounts() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM loyalty_accounts").Scan(&count)
	return count, err
}
