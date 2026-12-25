package points

import "errors"

var (
	ErrPrefectCannotAddPoints            = errors.New("старосты факультетов могут только снимать баллы")
	ErrPrefectCannotPenalizeOtherPrefect = errors.New("запрещено снимать баллы со старост других факультетов")
	ErrEmptyReason                       = errors.New("необходимо указать причину изменения баллов")
)

type UserRole string

const (
	RoleDirector UserRole = "director"
	RoleDean     UserRole = "dean"
	RoleTeacher  UserRole = "teacher"
	RoleStudent  UserRole = "student"
)

type ActorProfile struct {
	ID        int
	Role      UserRole
	HouseID   int
	IsPrefect bool
}

type PointsService struct{}


func (s *PointsService) ApplyPointsChange(actor, target ActorProfile, delta int, reason string) error {
	if delta == 0 || reason == "" {
		return ErrEmptyReason
	}
	if actor.Role == RoleStudent && actor.IsPrefect {
		if delta > 0 {
			return ErrPrefectCannotAddPoints
		}
		if target.IsPrefect && actor.HouseID != target.HouseID {
			return ErrPrefectCannotPenalizeOtherPrefect
		}
	}
	return nil
}
