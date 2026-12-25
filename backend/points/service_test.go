package points

import "testing"

func TestApplyPointsChange_PrefectRestrictions(t *testing.T) {
	svc := &PointsService{}
	prefectGryffindor := ActorProfile{ID: 1, Role: RoleStudent, HouseID: 1, IsPrefect: true}
	prefectSlytherin := ActorProfile{ID: 2, Role: RoleStudent, HouseID: 2, IsPrefect: true}
	studentSlytherin := ActorProfile{ID: 3, Role: RoleStudent, HouseID: 2, IsPrefect: false}

	if err := svc.ApplyPointsChange(prefectGryffindor, studentSlytherin, 10, "Хороший ответ"); err != ErrPrefectCannotAddPoints {
		t.Fatalf("ожидалась ошибка начисления баллов старостой, получено: %v", err)
	}
	if err := svc.ApplyPointsChange(prefectGryffindor, prefectSlytherin, -5, "Нарушение"); err != ErrPrefectCannotPenalizeOtherPrefect {
		t.Fatalf("ожидалась ошибка снятия баллов со старосты другого факультета, получено: %v", err)
	}
	if err := svc.ApplyPointsChange(prefectGryffindor, studentSlytherin, -5, "Нарушение комендантского часа"); err != nil {
		t.Fatalf("ожидалось успешное снятие баллов, получено: %v", err)
	}
}
