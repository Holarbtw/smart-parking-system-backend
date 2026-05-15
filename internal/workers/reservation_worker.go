package workers

import (
	"context"
	"log/slog"
	"smart-parking-system/internal/core/ports"
	"time"
)

const tickerIntervalMinutes = 1

type ReservationWorker struct {
	resService ports.ReservationService
}

func NewReservationWorker(resService ports.ReservationService) *ReservationWorker {
	return &ReservationWorker{
		resService: resService,
	}
}

func (rw *ReservationWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(tickerIntervalMinutes * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rw.resService.ProcessExpiredReservations(ctx)
		case <-ctx.Done():
			slog.Info("worker stopped")
			return
		}
	}
}
