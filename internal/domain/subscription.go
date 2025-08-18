package domain

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          int64
	ServiceName string
	Price       int64
	UserID      uuid.UUID
	StartDate   time.Time // всегда 1-е число месяца
	EndDate     *time.Time
}
