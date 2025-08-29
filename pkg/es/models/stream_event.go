package models

import (
	"github.com/emorydu/mgolib/pkg/core/domain"
	"github.com/emorydu/mgolib/pkg/core/metadata"

	uuid "github.com/satori/go.uuid"
)

type StreamEvent struct {
	EventID  uuid.UUID
	Version  int64
	Position int64
	Event    domain.IDomainEvent
	Metadata metadata.Metadata
}
