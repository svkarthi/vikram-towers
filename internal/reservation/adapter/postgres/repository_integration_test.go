//go:build integration

package postgres_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	guestpg "github.com/vikram-towers/hotel-management/internal/guest/adapter/postgres"
	guestdomain "github.com/vikram-towers/hotel-management/internal/guest/domain"
	respg "github.com/vikram-towers/hotel-management/internal/reservation/adapter/postgres"
	resapp "github.com/vikram-towers/hotel-management/internal/reservation/application"
	resdomain "github.com/vikram-towers/hotel-management/internal/reservation/domain"
	roompg "github.com/vikram-towers/hotel-management/internal/room/adapter/postgres"
	roomdomain "github.com/vikram-towers/hotel-management/internal/room/domain"
	"github.com/vikram-towers/hotel-management/platform/database"
)

func TestPostgresReservationConcurrencyAndExclusion(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("DATABASE_URL not set; skipping PostgreSQL integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := database.Connect(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	roomRepo := roompg.NewRepository(pool.Pool)
	guestRepo := guestpg.NewRepository(pool.Pool)
	resRepo := respg.NewRepository(pool.Pool)
	svc := resapp.NewService(resRepo, nil)

	suffix := time.Now().Format("150405.000")
	rt, err := roomRepo.CreateRoomType(ctx, roomdomain.RoomType{
		Name: "IntTest-" + suffix, MaxAdults: 2, BaseTariffPaise: 250000, CurrencyCode: "INR", IsActive: true,
	})
	if err != nil {
		t.Fatalf("create room type: %v", err)
	}
	rm, err := roomRepo.CreateRoom(ctx, roomdomain.Room{
		RoomNumber: "IT-" + suffix, RoomTypeID: rt.ID, OperationalStatus: roomdomain.StatusAvailable, IsActive: true,
	})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	ref, _ := guestdomain.GenerateGuestRef()
	g, err := guestRepo.Create(ctx, guestdomain.Guest{GuestRef: ref, FullName: "Test Guest", Phone: "+919999999999"})
	if err != nil {
		t.Fatalf("create guest: %v", err)
	}

	// Launch 8 concurrent reservation requests for the exact same room and overlapping dates
	var wg sync.WaitGroup
	var mu sync.Mutex
	succeeded := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.CreateReservation(ctx, resapp.CreateReservationCommand{
				GuestID:       g.ID,
				CheckInDate:   "2027-01-10",
				CheckOutDate:  "2027-01-12",
				RoomIDs:       []string{rm.ID},
				Adults:        2,
				BookingSource: resdomain.SourceWalkIn,
			})
			if err == nil {
				mu.Lock()
				succeeded++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if succeeded != 1 {
		t.Fatalf("expected exactly 1 concurrent reservation to succeed via PostgreSQL exclusion constraint, got %d", succeeded)
	}
}
