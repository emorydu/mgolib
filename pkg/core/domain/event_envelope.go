package domain

import (
	"github.com/emorydu/mgolib/pkg/core/metadata"
)

type EventEnvelope struct {
	EventData interface{}
	Metadata  metadata.Metadata
}
