package impl

import (
	"context"
	"encoding/json"

	apptypes "go_gin_web_test/appTypes"
	"go_gin_web_test/services"
	"log"

	"github.com/twmb/franz-go/pkg/kgo"
)

type KafkaService struct {
	mainKafka apptypes.MainKafka
}

func NewKafkaServiceImpl(mainKafka apptypes.MainKafka) services.KafkaServices {
	return &KafkaService{mainKafka: mainKafka}
}

func (p *KafkaService) Publish(ctx context.Context, topic string, key []byte, value any) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}

	record := &kgo.Record{
		Topic: topic,
		Key:   key,
		Value: b,
	}

	// 异步发，带回调
	p.mainKafka.Produce(ctx, record, func(r *kgo.Record, err error) {
		if err != nil {
			log.Printf("produce fail topic=%s key=%s err=%v", topic, string(key), err)
			// 可以在这里埋 metric / alert
		}
	})

	return nil
}
