package services

import (
	"context"
	"fmt"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
)

type AdminLogsService struct {
	logsRepo ports.AdminLogsRepository
}

func NewAdminLogsService(repo ports.AdminLogsRepository) *AdminLogsService {
	return &AdminLogsService{
		logsRepo: repo,
	}
}

func (s *AdminLogsService) Create(ctx context.Context, log domain.AdminAuditLog) error {
	err := s.logsRepo.Create(ctx, log)
	if err != nil {
		return fmt.Errorf("service.admin_logs.Create: %w", err)
	}
	return nil
}
