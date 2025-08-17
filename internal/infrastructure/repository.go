package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Subscription struct {
	ID          int64
	ServiceName string
	Price       int32
	UserID      uuid.UUID
	StartDate   time.Time // всегда 1-е число месяца
	EndDate     *time.Time
}

type Repository struct{ db *DB }

func NewRepository(db *DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, s *Subscription) (*Subscription, error) {
	q := `INSERT INTO subscriptions(service_name, price, user_id, start_date, end_date)
          VALUES ($1,$2,$3,$4,$5) RETURNING id`

	err := r.db.Pool.QueryRow(ctx, q, s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate).Scan(&s.ID)
	if err != nil {
		return nil, fmt.Errorf("insert: %w", err)
	}

	return s, nil
}

func (r *Repository) Get(ctx context.Context, id int) (*Subscription, error) {
	q := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id=$1`
	row := r.db.Pool.QueryRow(ctx, q, id)

	var s Subscription

	var end *time.Time
	if err := row.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &end); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("select by id: %w", err)
	}

	s.EndDate = end

	return &s, nil
}

func (r *Repository) List(ctx context.Context) ([]Subscription, error) {
	q := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions ORDER BY id`

	rows, err := r.db.Pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}

	defer rows.Close()

	var out []Subscription

	for rows.Next() {
		var s Subscription

		var end *time.Time
		if err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &end); err != nil {
			return nil, err
		}

		s.EndDate = end
		out = append(out, s)
	}

	return out, rows.Err()
}

func (r *Repository) Update(ctx context.Context, id int, upd Subscription) (*Subscription, error) {
	q := `UPDATE subscriptions
          SET service_name = COALESCE($2, service_name),
              price        = COALESCE($3, price),
              start_date   = COALESCE($4, start_date),
              end_date     = $5
          WHERE id=$1
          RETURNING id, service_name, price, user_id, start_date, end_date`

	var s Subscription

	var end *time.Time

	err := r.db.Pool.QueryRow(ctx, q,
		id,
		nullString(upd.ServiceName),
		nullInt32(upd.Price),
		nullDate(upd.StartDate),
		upd.EndDate,
	).Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &end)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("update: %w", err)
	}

	s.EndDate = end

	return &s, nil
}

func (r *Repository) Delete(ctx context.Context, id int) (bool, error) {
	cmd, err := r.db.Pool.Exec(ctx, `DELETE FROM subscriptions WHERE id=$1`, id)
	if err != nil {
		return false, fmt.Errorf("delete: %w", err)
	}

	return cmd.RowsAffected() > 0, nil
}

// Summary считает сумму помесячной стоимости в пересечении [from, to] по месяцам (включительно).
func (r *Repository) Summary(ctx context.Context, from, to time.Time, userID *uuid.UUID, serviceName *string) (int64, error) {
	// оба are first day of month
	q := `WITH filtered AS (
            SELECT * FROM subscriptions
            WHERE ($1::uuid IS NULL OR user_id = $1)
              AND ($2::text IS NULL OR service_name ILIKE $2)
          ), expanded AS (
            SELECT generate_series(
                      GREATEST(date_trunc('month', start_date), $3::date),
                      LEAST(date_trunc('month', COALESCE(end_date, $4::date)), $4::date),
                      INTERVAL '1 month') AS m,
                   price
            FROM filtered
            WHERE date_trunc('month', start_date) <= $4::date
              AND date_trunc('month', COALESCE(end_date, $4::date)) >= $3::date
          )
          SELECT COALESCE(SUM(price),0) AS total FROM expanded;`

	var sid = userID

	var sname = serviceName
	if sname != nil && *sname != "" {
		v := "%" + *sname + "%"
		sname = &v
	}

	var total int64
	if err := r.db.Pool.QueryRow(ctx, q, sid, sname, from, to).Scan(&total); err != nil {
		return 0, fmt.Errorf("summary: %w", err)
	}

	return total, nil
}

// helpers для COALESCE параметров.
func nullString(v string) *string {
	if v == "" {
		return nil
	}

	return &v
}

func nullInt32(v int32) *int32 {
	if v == 0 {
		return nil
	}

	return &v
}

func nullDate(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}

	return &t
}
