package events

import (
	"context"
	"log/slog"

	db "github.com/andyjsmith/quicksand/internal/db/generated"
	"github.com/google/uuid"
)

type EventManager struct {
	DB *db.Queries
}

type EventType uint16

const (
	EventTypeUnknown EventType = 0

	EventTypeDeploymentConnected EventType = 100
	EventTypeDeploymentCreated   EventType = 101
	EventTypeDeploymentDeleted   EventType = 102
	EventTypeDeploymentStarted   EventType = 103
	EventTypeDeploymentStopped   EventType = 104
	EventTypeDeploymentRestarted EventType = 105
	EventTypeDeploymentSuspended EventType = 106
	EventTypeDeploymentResumed   EventType = 107

	EventTypeTemplateCreated  EventType = 200
	EventTypeTemplateDeleted  EventType = 201
	EventTypeTemplateModified EventType = 202

	EventTypeFileUploaded   EventType = 300
	EventTypeFileDownloaded EventType = 301
)

func (e EventType) String() string {
	eventTypeStrings := map[EventType]string{
		EventTypeUnknown: "Unknown event",

		EventTypeDeploymentConnected: "Deployment connected",
		EventTypeDeploymentCreated:   "Deployment created",
		EventTypeDeploymentDeleted:   "Deployment deleted",
		EventTypeDeploymentStarted:   "Deployment started",
		EventTypeDeploymentStopped:   "Deployment stopped",
		EventTypeDeploymentRestarted: "Deployment restarted",
		EventTypeDeploymentSuspended: "Deployment suspended",
		EventTypeDeploymentResumed:   "Deployment resumed",

		EventTypeTemplateCreated:  "Template created",
		EventTypeTemplateDeleted:  "Template deleted",
		EventTypeTemplateModified: "Template modified",

		EventTypeFileUploaded:   "File uploaded",
		EventTypeFileDownloaded: "File downloaded",
	}

	if eventString, ok := eventTypeStrings[e]; ok {
		return eventString
	}

	return "Unknown event"
}

func NewManager(DB *db.Queries) *EventManager {
	return &EventManager{
		DB: DB,
	}
}

func (m *EventManager) Create(eventType EventType, userID uuid.UUID, message string) {
	err := m.DB.CreateEvent(context.Background(), db.CreateEventParams{
		Type:    int16(eventType),
		UserID:  userID,
		Message: message,
	})

	if err != nil {
		slog.Error(
			"URGENT: Failed to insert event into DB. "+err.Error(),
			slog.Int("eventType", int(eventType)),
			slog.String("message", message),
			slog.String("userID", userID.String()),
		)
	}
}
