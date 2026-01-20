package queue

import (
	"context"
	"encoding/json"
	"log"

	"go-log-service/internal/dto"
	"go-log-service/internal/service"

	"github.com/IBM/sarama"
)

type AuthnLogConsumer struct {
	service service.AuthnLogService
}

func NewAuthnLogConsumer(service service.AuthnLogService) *AuthnLogConsumer {
	return &AuthnLogConsumer{
		service: service,
	}
}

func (c *AuthnLogConsumer) Start(
	brokers []string,
	topic string,
	groupID string,
) {
	config := sarama.NewConfig()
	config.Version = sarama.V2_8_0_0
	config.Consumer.Offsets.Initial = sarama.OffsetNewest

	consumerGroup, err := sarama.NewConsumerGroup(
		brokers,
		groupID,
		config,
	)
	if err != nil {
		log.Fatalf("❌ Failed to create authn consumer group: %v", err)
	}

	handler := &authnConsumerHandler{
		service: c.service,
	}

	go func() {
		for {
			err := consumerGroup.Consume(
				context.Background(),
				[]string{topic},
				handler,
			)
			if err != nil {
				log.Printf("❌ Authn Kafka consume error: %v", err)
			}
		}
	}()
}

type authnConsumerHandler struct {
	service service.AuthnLogService
}

func (h *authnConsumerHandler) Setup(_ sarama.ConsumerGroupSession) error {
	log.Println("✅ Authn Kafka consumer setup complete")
	return nil
}

func (h *authnConsumerHandler) Cleanup(_ sarama.ConsumerGroupSession) error {
	return nil
}

func (h *authnConsumerHandler) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {

	for msg := range claim.Messages() {
		log.Println("📥 Authn Kafka message received:", string(msg.Value))

		var audit dto.AuthnAuditDto
		if err := json.Unmarshal(msg.Value, &audit); err != nil {
			log.Printf("❌ Failed to parse authn Kafka message: %v", err)
			continue
		}

		_, err := h.service.PostAudit(audit)
		if err != nil {
			log.Printf("❌ Failed to save authn audit log: %v", err)
		} else {
			log.Println("✅ Authn audit log saved successfully")
		}

		session.MarkMessage(msg, "")
	}

	return nil
}
