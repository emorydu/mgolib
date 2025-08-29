package projection

import (
	"context"

	"github.com/emorydu/mgolib/pkg/es/models"
)

type IProjection interface {
	ProcessEvent(ctx context.Context, streamEvent *models.StreamEvent) error
}
