package schedule

import "errors"

var ErrClassroomUnavailable = errors.New("учебный класс недоступен")

type Classroom struct {
	ID          int
	Name        string
	RoomType    string
	Capacity    int
	IsAvailable bool
}

type PitchBooking struct {
	ID          int
	HouseID     int
	CaptainID   int
	BookingDate string
	SlotNumber  int
	Purpose     string
	Status      string
}

type ScheduleService struct{}

func (s *ScheduleService) ValidateClassroom(room Classroom, groupSize int) error {
	if !room.IsAvailable || room.Capacity < groupSize {
		return ErrClassroomUnavailable
	}
	return nil
}
