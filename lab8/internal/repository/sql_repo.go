package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"lab8/internal/model"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

type SQLRepository struct {
	db     *sql.DB
	driver string
}

// NewSQLRepository creates a repository for SQLite or PostgreSQL.
// driver should be "sqlite" or "postgres" (or "pgx").
func NewSQLRepository(driver, dsn string) (*SQLRepository, error) {
	sqlDriver := driver
	if driver == "postgres" {
		sqlDriver = "pgx"
	}

	db, err := sql.Open(sqlDriver, dsn)
	if sqlDriver == "sqlite" {
		db.SetMaxOpenConns(1)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	repo := &SQLRepository{
		db:     db,
		driver: driver,
	}

	if err := repo.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return repo, nil
}

func (r *SQLRepository) Close() error {
	return r.db.Close()
}

func (r *SQLRepository) ph(idx *int) string {
	current := *idx
	*idx++
	if r.driver == "postgres" || r.driver == "pgx" {
		return fmt.Sprintf("$%d", current)
	}
	return "?"
}

func (r *SQLRepository) migrate(ctx context.Context) error {
	var query string
	if r.driver == "postgres" || r.driver == "pgx" {
		query = `
		CREATE TABLE IF NOT EXISTS users (
			id BIGSERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			email VARCHAR(255) NOT NULL UNIQUE,
			age INT NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL,
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_users_name ON users(name);
		CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
		CREATE INDEX IF NOT EXISTS idx_users_age ON users(age);
		`
	} else {
		query = `
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT NOT NULL UNIQUE,
			age INTEGER NOT NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_users_name ON users(name);
		CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
		CREATE INDEX IF NOT EXISTS idx_users_age ON users(age);
		`
	}

	_, err := r.db.ExecContext(ctx, query)
	return err
}

func (r *SQLRepository) isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint") ||
		strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "23505")
}

func (r *SQLRepository) Create(ctx context.Context, user *model.User) error {
	now := time.Now().UTC()
	user.CreatedAt = now
	user.UpdatedAt = now

	if r.driver == "postgres" || r.driver == "pgx" {
		query := `
			INSERT INTO users (name, email, age, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id
		`
		err := r.db.QueryRowContext(ctx, query, user.Name, user.Email, user.Age, user.CreatedAt, user.UpdatedAt).Scan(&user.ID)
		if err != nil {
			if r.isUniqueViolation(err) {
				return ErrEmailAlreadyExists
			}
			return err
		}
		return nil
	}

	// SQLite
	query := `
		INSERT INTO users (name, email, age, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(ctx, query, user.Name, user.Email, user.Age, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		if r.isUniqueViolation(err) {
			return ErrEmailAlreadyExists
		}
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = id
	return nil
}

func (r *SQLRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	idx := 1
	query := fmt.Sprintf(`
		SELECT id, name, email, age, created_at, updated_at
		FROM users
		WHERE id = %s
	`, r.ph(&idx))

	var u model.User
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Age,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &u, nil
}

func (r *SQLRepository) GetAll(ctx context.Context, filter model.UserFilter, pagination model.Pagination) ([]model.User, int64, error) {
	idx := 1
	var conditions []string
	var args []any

	if filter.Name != "" {
		conditions = append(conditions, fmt.Sprintf("LOWER(name) LIKE LOWER(%s)", r.ph(&idx)))
		args = append(args, "%"+strings.TrimSpace(filter.Name)+"%")
	}

	if filter.Email != "" {
		conditions = append(conditions, fmt.Sprintf("LOWER(email) LIKE LOWER(%s)", r.ph(&idx)))
		args = append(args, "%"+strings.TrimSpace(filter.Email)+"%")
	}

	if filter.Age != nil {
		conditions = append(conditions, fmt.Sprintf("age = %s", r.ph(&idx)))
		args = append(args, *filter.Age)
	}

	if filter.MinAge != nil {
		conditions = append(conditions, fmt.Sprintf("age >= %s", r.ph(&idx)))
		args = append(args, *filter.MinAge)
	}

	if filter.MaxAge != nil {
		conditions = append(conditions, fmt.Sprintf("age <= %s", r.ph(&idx)))
		args = append(args, *filter.MaxAge)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	countQuery := "SELECT COUNT(*) FROM users" + whereClause
	var total int64
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []model.User{}, 0, nil
	}

	limitPh := r.ph(&idx)
	offsetPh := r.ph(&idx)
	dataQuery := fmt.Sprintf(`
		SELECT id, name, email, age, created_at, updated_at
		FROM users
		%s
		ORDER BY id ASC
		LIMIT %s OFFSET %s
	`, whereClause, limitPh, offsetPh)

	dataArgs := append([]any{}, args...)
	dataArgs = append(dataArgs, pagination.Limit, pagination.Offset())

	rows, err := r.db.QueryContext(ctx, dataQuery, dataArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := make([]model.User, 0, pagination.Limit)
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Age, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *SQLRepository) Update(ctx context.Context, id int64, req model.UpdateUserRequest) (*model.User, error) {
	idx := 1
	var setClauses []string
	var args []any

	if req.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = %s", r.ph(&idx)))
		args = append(args, strings.TrimSpace(*req.Name))
	}
	if req.Email != nil {
		setClauses = append(setClauses, fmt.Sprintf("email = %s", r.ph(&idx)))
		args = append(args, strings.TrimSpace(*req.Email))
	}
	if req.Age != nil {
		setClauses = append(setClauses, fmt.Sprintf("age = %s", r.ph(&idx)))
		args = append(args, *req.Age)
	}

	updatedAt := time.Now().UTC()
	setClauses = append(setClauses, fmt.Sprintf("updated_at = %s", r.ph(&idx)))
	args = append(args, updatedAt)

	idPh := r.ph(&idx)
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE users
		SET %s
		WHERE id = %s
	`, strings.Join(setClauses, ", "), idPh)

	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		if r.isUniqueViolation(err) {
			return nil, ErrEmailAlreadyExists
		}
		return nil, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, ErrNotFound
	}

	return r.GetByID(ctx, id)
}

func (r *SQLRepository) Delete(ctx context.Context, id int64) error {
	idx := 1
	query := fmt.Sprintf("DELETE FROM users WHERE id = %s", r.ph(&idx))

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}
