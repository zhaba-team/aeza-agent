package rabbit

import (
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Monitor struct {
	conn      *amqp.Connection
	channel   *amqp.Channel
	queueName string
	isReady   bool
	mu        sync.RWMutex
	errors    chan *amqp.Error
}

func NewMonitor(conn *amqp.Connection, ch *amqp.Channel, queueName string) *Monitor {
	m := &Monitor{
		conn:      conn,
		channel:   ch,
		queueName: queueName,
		isReady:   true,
		errors:    make(chan *amqp.Error),
	}

	// Подписываемся на уведомления о закрытии соединения
	m.channel.NotifyClose(m.errors)

	// Запускаем мониторинг соединения
	go m.monitorConnection()

	return m
}

func (m *Monitor) monitorConnection() {
	for {
		select {
		case err := <-m.errors:
			if err != nil {
				m.mu.Lock()
				m.isReady = false
				m.mu.Unlock()
				return
			}
		case <-time.After(30 * time.Second):
			// Периодическая проверка соединения
			if m.conn.IsClosed() {
				m.mu.Lock()
				m.isReady = false
				m.mu.Unlock()
				return
			}
		}
	}
}

func (m *Monitor) IsReady() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.isReady && !m.conn.IsClosed()
}

func (m *Monitor) HealthCheck() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	health := map[string]interface{}{
		"rabbitmq_connected": m.isReady && !m.conn.IsClosed(),
		"queue_name":         m.queueName,
		"timestamp":          time.Now().Format(time.RFC3339),
	}

	if m.channel != nil {
		queue, err := m.channel.QueueInspect(m.queueName)
		if err == nil {
			health["queue_messages"] = queue.Messages
			health["queue_consumers"] = queue.Consumers
		} else {
			health["queue_error"] = err.Error()
		}
	}

	return health
}
