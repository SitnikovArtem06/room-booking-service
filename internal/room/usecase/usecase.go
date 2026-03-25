package roomusecase

import (
	"context"
	"strings"

	roommodel "github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/room/model"
)

type Service struct {
	repository repository
}

func New(repository repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Create(ctx context.Context, command roommodel.CreateRoomCommand) (roommodel.Room, error) {
	if command.Description != nil {
		description := *command.Description
		description = strings.TrimSpace(description)
		command.Description = &description
	}

	if command.Capacity != nil && *command.Capacity <= 0 {
		return roommodel.Room{}, ErrInvalidRequest
	}

	room, err := s.repository.Create(ctx, command)
	if err != nil {
		return roommodel.Room{}, err
	}

	return room, nil
}

func (s *Service) List(ctx context.Context) ([]roommodel.Room, error) {
	rooms, err := s.repository.List(ctx)
	if err != nil {
		return nil, err
	}

	return rooms, nil
}
