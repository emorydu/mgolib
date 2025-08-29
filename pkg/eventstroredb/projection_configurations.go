package eventstroredb

import (
	"github.com/emorydu/mgolib/pkg/es/contracts/projection"
)

type ProjectionsConfigurations struct {
	Projections []projection.IProjection
}
