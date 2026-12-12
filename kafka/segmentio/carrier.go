// Package segmentio provides OpenTelemetry propagation for segmentio/kafka-go.
package segmentio

import (
	"github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel/propagation"
)

type kafkaCarrier struct {
	hdrs []kafka.Header
}

var _ propagation.TextMapCarrier = (*kafkaCarrier)(nil)

// NewKafkaCarrier adapts headers to an OpenTelemetry TextMapCarrier.
// After injecting context, assign Headers() back to the Kafka message to retain
// any headers appended during injection.
func NewKafkaCarrier(hdrs []kafka.Header) *kafkaCarrier {
	return &kafkaCarrier{
		hdrs: hdrs,
	}
}

func (c *kafkaCarrier) Get(k string) string {
	for _, h := range c.hdrs {
		if h.Key == k {
			return string(h.Value)
		}
	}
	return ""
}

func (c *kafkaCarrier) Set(k, v string) {
	for i, h := range c.hdrs {
		if h.Key == k {
			c.hdrs[i].Value = []byte(v)
			return
		}
	}
	c.hdrs = append(c.hdrs, kafka.Header{Key: k, Value: []byte(v)})
}

func (c *kafkaCarrier) Keys() (keys []string) {
	for _, h := range c.hdrs {
		keys = append(keys, h.Key)
	}
	return
}

func (c *kafkaCarrier) Headers() []kafka.Header {
	return c.hdrs
}
