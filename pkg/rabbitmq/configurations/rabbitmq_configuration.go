package configurations

import (
	consumerConfigurations "github.com/emorydu/mgolib/pkg/rabbitmq/consumer/configurations"
	producerConfigurations "github.com/emorydu/mgolib/pkg/rabbitmq/producer/configurations"
)

type RabbitMQConfiguration struct {
	ProducersConfigurations []*producerConfigurations.RabbitMQProducerConfiguration
	ConsumersConfigurations []*consumerConfigurations.RabbitMQConsumerConfiguration
}
