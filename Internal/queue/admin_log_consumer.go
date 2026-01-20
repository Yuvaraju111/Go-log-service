package queue

import (
	"context"
	"encoding/json"
	"log"

	"github.com/IBM/sarama"

	"go-log-service/internal/dto"
	"go-log-service/internal/service"
)

type AdminLogConsumer struct {
	consumerGroup sarama.ConsumerGroup
	service       service.AdminLogService
	topic         string
}

func NewAdminLogConsumer(
	brokers []string,
	groupID string,
	topic string,
	adminLogService service.AdminLogService,
) (*AdminLogConsumer, error) {

	config := sarama.NewConfig()
	config.Version = sarama.V2_8_0_0
	config.Consumer.Offsets.Initial = sarama.OffsetNewest
	config.Consumer.Return.Errors = true

	consumerGroup, err := sarama.NewConsumerGroup(brokers, groupID, config)
	if err != nil {
		return nil, err
	}

	return &AdminLogConsumer{
		consumerGroup: consumerGroup,
		service:       adminLogService,
		topic:         topic,
	}, nil
}

// Start consuming messages
func (c *AdminLogConsumer) Start(ctx context.Context) {
	handler := &adminLogHandler{
		service: c.service,
	}

	go func() {
		for {
			if err := c.consumerGroup.Consume(ctx, []string{c.topic}, handler); err != nil {
				log.Printf("Kafka consume error: %v", err)
			}
		}
	}()
}

// Cleanup on shutdown
func (c *AdminLogConsumer) Close() error {
	return c.consumerGroup.Close()
}

/* =======================
   Kafka Handler
======================= */

type adminLogHandler struct {
	service service.AdminLogService
}

func (h *adminLogHandler) Setup(_ sarama.ConsumerGroupSession) error {
	log.Println("Kafka consumer setup complete")
	return nil
}

func (h *adminLogHandler) Cleanup(_ sarama.ConsumerGroupSession) error {
	return nil
}

func (h *adminLogHandler) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {

	for msg := range claim.Messages() {
		var auditDto dto.AuditDto

		if err := json.Unmarshal(msg.Value, &auditDto); err != nil {
			log.Printf("Failed to parse Kafka message: %v", err)
			continue
		}

		// Call service (same as Java @KafkaListener)
		if err := h.service.PostAudit(auditDto); err != nil {
			log.Printf("Failed to save audit log: %v", err)
		}

		session.MarkMessage(msg, "")
	}

	return nil
}
