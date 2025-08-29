package consumercontracts

import (
	"github.com/emorydu/mgolib/pkg/core/messaging/consumer"
	messagingTypes "github.com/emorydu/mgolib/pkg/core/messaging/types"
	"github.com/emorydu/mgolib/pkg/rabbitmq/consumer/configurations"
	"github.com/emorydu/mgolib/pkg/rabbitmq/types"
)

type ConsumerFactory interface {
	CreateConsumer(
		consumerConfiguration *configurations.RabbitMQConsumerConfiguration,
		isConsumedNotifications ...func(message messagingTypes.IMessage),
	) (consumer.Consumer, error)

	Connection() types.IConnection
}
