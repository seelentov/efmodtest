package postgres

import (
	"context"
	"database/sql"
	"efmobtest/internal/model"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type SubscriptionRepo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *SubscriptionRepo {
	return &SubscriptionRepo{db: db}
}

func (r *SubscriptionRepo) Create(ctx context.Context, sub model.Subscription) (int, error) {
	startDate, endDate, err := sub.ParseDates()
	if err != nil {
		return 0, fmt.Errorf("parse dates: %w", err)
	}

	var id int
	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	err = r.db.QueryRow(ctx, query,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		startDate,
		endDate,
	).Scan(&id)
	return id, err
}

func (r *SubscriptionRepo) GetAll(ctx context.Context) ([]model.Subscription, error) {
	rows, err := r.db.Query(ctx, "SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []model.Subscription
	for rows.Next() {
		var id int
		var service string
		var price int
		var uid uuid.UUID
		var startDB, endDB sql.NullTime

		err := rows.Scan(&id, &service, &price, &uid, &startDB, &endDB)
		if err != nil {
			return nil, err
		}

		var startT, endT *time.Time
		if startDB.Valid {
			startT = &startDB.Time
		}
		if endDB.Valid {
			t := endDB.Time
			endT = &t
		}

		subs = append(subs, model.FromDB(id, service, price, uid, startT, endT))
	}
	return subs, nil
}

func (r *SubscriptionRepo) GetByID(ctx context.Context, id int) (model.Subscription, error) {
	var sub model.Subscription
	var uid uuid.UUID
	var startDB, endDB sql.NullTime

	query := "SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id = $1"
	err := r.db.QueryRow(ctx, query, id).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &uid, &startDB, &endDB,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return sub, fmt.Errorf("not found")
		}
		return sub, err
	}
	sub.UserID = uid
	var startT, endT *time.Time
	if startDB.Valid {
		startT = &startDB.Time
	}
	if endDB.Valid {
		t := endDB.Time
		endT = &t
	}
	sub = model.FromDB(sub.ID, sub.ServiceName, sub.Price, uid, startT, endT)
	return sub, nil
}

func (r *SubscriptionRepo) Update(ctx context.Context, id int, sub model.Subscription) error {
	startDate, endDate, err := sub.ParseDates()
	if err != nil {
		return fmt.Errorf("parse dates: %w", err)
	}

	query := `
		UPDATE subscriptions
		SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5
		WHERE id = $6
	`
	_, err = r.db.Exec(ctx, query,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		startDate,
		endDate,
		id,
	)
	return err
}

func (r *SubscriptionRepo) Delete(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx, "DELETE FROM subscriptions WHERE id = $1", id)
	return err
}

type Filter struct {
	UserID      *uuid.UUID
	ServiceName *string
	PeriodStart *time.Time
	PeriodEnd   *time.Time
}

func (r *SubscriptionRepo) GetTotalCost(ctx context.Context, f Filter) (int, error) {
	query := `
		SELECT COALESCE(SUM(price), 0)
		FROM subscriptions
		WHERE ($1::uuid IS NULL OR user_id = $1)
		  AND ($2::text IS NULL OR service_name = $2)
		  AND start_date <= $4
		  AND (end_date IS NULL OR end_date >= $3)
	`
	var total int
	err := r.db.QueryRow(ctx, query,
		f.UserID,
		f.ServiceName,
		f.PeriodStart,
		f.PeriodEnd,
	).Scan(&total)
	return total, err
}
