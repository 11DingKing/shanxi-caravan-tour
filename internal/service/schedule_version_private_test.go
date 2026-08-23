package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"github.com/11DingKing/shanxi-caravan-tour/internal/store"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestConcurrentScheduleStartUsesVersionConflict(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "schedule.db")
	db1, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db1.Close()
	if err = store.Migrate(db1); err != nil {
		t.Fatal(err)
	}
	db2, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	routes := store.Routes{DB: db1}
	vehicles := store.Vehicles{DB: db1}
	now := time.Now().UTC()
	if err = routes.Create(context.Background(), domain.Route{ID: "route-race", Name: "Taihang", Region: "Shanxi", Status: domain.RoutePublished, Version: 1, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err = vehicles.Create(context.Background(), domain.Vehicle{ID: "vehicle-race", Plate: "晋A7001", Model: "RV", Status: domain.VehicleReady, Version: 1, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	scheduleRepo := store.ScheduleRepo{DB: db1}
	schedule := domain.TripSchedule{ID: "schedule-race", RouteID: "route-race", VehicleID: "vehicle-race", DriverID: "driver-1", Status: domain.ScheduleReady, StartAt: now.Add(-time.Hour), EndAt: now.Add(4 * time.Hour), Version: 1, CreatedAt: now, UpdatedAt: now, Stops: []domain.ScheduleStop{{ID: "stop-1", RouteID: "route-race", CampID: "camp-1", Name: "起点", Sequence: 1, ArriveAt: now.Add(-time.Minute), DepartAt: now.Add(time.Minute)}}}
	if err = scheduleRepo.Create(context.Background(), schedule); err != nil {
		t.Fatal(err)
	}
	service1 := ScheduleService{Repo: store.ScheduleRepo{DB: db1}, Routes: routes, Vehicles: vehicles}
	service2 := ScheduleService{Repo: store.ScheduleRepo{DB: db2}, Routes: store.Routes{DB: db2}, Vehicles: store.Vehicles{DB: db2}}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	wg.Add(2)
	go func() { defer wg.Done(); results <- service1.Start(context.Background(), schedule.ID, now) }()
	go func() { defer wg.Done(); results <- service2.Start(context.Background(), schedule.ID, now) }()
	wg.Wait()
	close(results)
	successes := 0
	conflicts := 0
	for result := range results {
		if result == nil {
			successes++
		}
		if result == domain.ErrConflict {
			conflicts++
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("concurrent starts: successes=%d conflicts=%d", successes, conflicts)
	}
	got, err := scheduleRepo.Get(context.Background(), schedule.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ScheduleRunning || got.Version != 2 {
		t.Fatalf("schedule state: status=%s version=%d", got.Status, got.Version)
	}
}
