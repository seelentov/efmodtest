package model

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          int       `json:"id" db:"id"`
	ServiceName string    `json:"service_name" db:"service_name" binding:"required"`
	Price       int       `json:"price" db:"price" binding:"required,gte=0"`
	UserID      uuid.UUID `json:"user_id" db:"user_id" binding:"required"`
	StartDate   string    `json:"start_date" binding:"required,datetime=01-2006"`
	EndDate     *string   `json:"end_date,omitempty" db:"end_date"`
}

func (s *Subscription) ParseDates() (startDate, endDate *time.Time, err error) {
	start, err := time.Parse("01-2006", s.StartDate)
	if err != nil {
		return nil, nil, err
	}
	startDate = &start

	if s.EndDate != nil {
		end, err := time.Parse("01-2006", *s.EndDate)
		if err != nil {
			return nil, nil, err
		}
		endDate = &end
	}
	return startDate, endDate, nil
}

func FromDB(id int, serviceName string, price int, userID uuid.UUID, startDB, endDB *time.Time) Subscription {
	startStr := ""
	if startDB != nil {
		startStr = startDB.Format("01-2006")
	}
	var endStr *string = nil
	if endDB != nil {
		s := endDB.Format("01-2006")
		endStr = &s
	}
	return Subscription{
		ID:          id,
		ServiceName: serviceName,
		Price:       price,
		UserID:      userID,
		StartDate:   startStr,
		EndDate:     endStr,
	}
}
