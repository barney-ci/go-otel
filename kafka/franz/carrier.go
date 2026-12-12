// Package franz provides OpenTelemetry propagation for twmb/franz-go.
package franz

import (
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/propagation"
)

type franzKafkaCarrier struct {
	hdrs []kgo.RecordHeader
}

var _ propagation.TextMapCarrier = (*franzKafkaCarrier)(nil)

// NewFranzKafkaCarrier adapts headers to an OpenTelemetry TextMapCarrier.
// After injecting context, assign Headers() back to the Kafka record to retain
// any headers appended during injection.
func NewFranzKafkaCarrier(hdrs []kgo.RecordHeader) *franzKafkaCarrier {
	return &franzKafkaCarrier{
		hdrs: hdrs,
	}
}

func (c *franzKafkaCarrier) Get(k string) string {
	for _, h := range c.hdrs {
		if h.Key == k {
			return string(h.Value)
		}
	}
	return ""
}

func (c *franzKafkaCarrier) Set(k, v string) {
	for i, h := range c.hdrs {
		if h.Key == k {
			c.hdrs[i].Value = []byte(v)
			return
		}
	}
	c.hdrs = append(c.hdrs, kgo.RecordHeader{Key: k, Value: []byte(v)})
}

func (c *franzKafkaCarrier) Keys() (keys []string) {
	for _, h := range c.hdrs {
		keys = append(keys, h.Key)
	}
	return
}

func (c *franzKafkaCarrier) Headers() []kgo.RecordHeader {
	return c.hdrs
}
