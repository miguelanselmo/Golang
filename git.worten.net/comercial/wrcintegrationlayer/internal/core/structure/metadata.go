package structure

import (
	"time"
)

type Metadata struct {
	Topic       string    `json:"-" bson:"topic"`
	Partition   int32     `json:"-" bson:"partition"`
	Offset      int64     `json:"-" bson:"offset"`
	PublishedAt time.Time `json:"-" bson:"published_at"`
	RequestID   string    `json:"-" bson:"request_id"`
	TracingID   string    `json:"-" bson:"tracing_id"`
}
