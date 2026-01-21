package dto

import (
	"time"

	"data-server/internal/domain/entity"
)

type CreateEventRequest struct {
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description" binding:"required"`
	Location    string    `json:"location" binding:"required"`
	DateTime    time.Time `json:"dateTime" binding:"required"`
	UserID      int64     `json:"userId"`
}

type UpdateEventRequest struct {
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description" binding:"required"`
	Location    string    `json:"location" binding:"required"`
	DateTime    time.Time `json:"dateTime" binding:"required"`
	UserID      int64     `json:"userId"`
}

type EventResponse struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	DateTime    time.Time `json:"dateTime"`
	UserID      int64     `json:"userId"`
}

func (r *CreateEventRequest) ToEntity() *entity.Event {
	return &entity.Event{
		Name:        r.Name,
		Description: r.Description,
		Location:    r.Location,
		DateTime:    r.DateTime,
		UserID:      r.UserID,
	}
}

func (r *UpdateEventRequest) ToEntity(id int64) *entity.Event {
	return &entity.Event{
		ID:          id,
		Name:        r.Name,
		Description: r.Description,
		Location:    r.Location,
		DateTime:    r.DateTime,
		UserID:      r.UserID,
	}
}

func FromEntity(event *entity.Event) EventResponse {
	return EventResponse{
		ID:          event.ID,
		Name:        event.Name,
		Description: event.Description,
		Location:    event.Location,
		DateTime:    event.DateTime,
		UserID:      event.UserID,
	}
}

func FromEntities(events []entity.Event) []EventResponse {
	responses := make([]EventResponse, 0, len(events))
	for _, event := range events {
		responses = append(responses, FromEntity(&event))
	}
	return responses
}
