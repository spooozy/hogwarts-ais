package discipline

import (
	"errors"
	"time"
)

var ErrMedicalExcused = errors.New("ученик освобождён по справке Больничного крыла")

type Detention struct {
	ID          int
	StudentID   int
	Supervisor  string
	Location    string
	ScheduledAt time.Time
	Status      string
}

type DisciplineService struct{}

func (s *DisciplineService) CanAssignDetention(scheduledAt time.Time, excusedUntil *time.Time) error {
	if excusedUntil != nil && !scheduledAt.After(*excusedUntil) {
		return ErrMedicalExcused
	}
	return nil
}
