package producercontracts

import (
	"github.com/emorydu/mgolib/pkg/core/messaging/producer"
	types2 "github.com/emorydu/mgolib/pkg/core/messaging/types"
	"github.com/emorydu/mgolib/pkg/rabbitmq/producer/configurations"
)

type ProducerFactory interface {
	CreateProducer(
		rabbitmqProducersConfiguration map[string]*configurations.RabbitMQProducerConfiguration,
		isProducedNotifications ...func(message types2.IMessage),
	) (producer.Producer, error)
}
