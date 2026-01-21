package usecase

import (
	"context"
	"errors"

	"data-server/internal/domain/entity"
	"data-server/internal/domain/repository"
)

var (
	ErrEventNotFound = errors.New("event not found")
	ErrInvalidEvent  = errors.New("invalid event data")
)

type EventUseCase interface {
	Create(ctx context.Context, event *entity.Event) error
	GetByID(ctx context.Context, id int64) (*entity.Event, error)
	GetAll(ctx context.Context) ([]entity.Event, error)
	Update(ctx context.Context, event *entity.Event) error
	Delete(ctx context.Context, id int64) error
}

type eventUseCase struct {
	eventRepo repository.EventRepository
}

func NewEventUseCase(eventRepo repository.EventRepository) EventUseCase {
	return &eventUseCase{
		eventRepo: eventRepo,
	}
}

func (u *eventUseCase) Create(ctx context.Context, event *entity.Event) error {
	if event.Name == "" || event.Description == "" || event.Location == "" {
		return ErrInvalidEvent
	}
	return u.eventRepo.Create(ctx, event)
}

func (u *eventUseCase) GetByID(ctx context.Context, id int64) (*entity.Event, error) {
	event, err := u.eventRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, ErrEventNotFound
	}
	return event, nil
}

func (u *eventUseCase) GetAll(ctx context.Context) ([]entity.Event, error) {
	return u.eventRepo.GetAll(ctx)
}

func (u *eventUseCase) Update(ctx context.Context, event *entity.Event) error {
	if event.Name == "" || event.Description == "" || event.Location == "" {
		return ErrInvalidEvent
	}
	return u.eventRepo.Update(ctx, event)
}

func (u *eventUseCase) Delete(ctx context.Context, id int64) error {
	return u.eventRepo.Delete(ctx, id)
}
