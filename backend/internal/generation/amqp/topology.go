package amqp

type Topology struct {
	Exchange     string
	Queue        string
	DeadExchange string
	DeadQueue    string
	DeadKey      string
	Binding      string
	Key          func(kind string) string
}

func GenerationTopology() Topology {
	return Topology{
		Exchange: ExchangeGeneration, Queue: QueueRequests,
		DeadExchange: ExchangeDead, DeadQueue: QueueDead, DeadKey: KeyDead,
		Binding: bindingPattern, Key: RoutingKey,
	}
}

const (
	QueueLevelUp     = "level_up"
	QueueLevelUpDead = "level_up.dead"
	keyLevelUp       = "level_up.requested"
)

func LevelUpTopology() Topology {
	return Topology{
		Exchange: QueueLevelUp, Queue: QueueLevelUp,
		DeadExchange: QueueLevelUpDead, DeadQueue: QueueLevelUpDead, DeadKey: QueueLevelUpDead,
		Binding: keyLevelUp, Key: func(string) string { return keyLevelUp },
	}
}

func (t Topology) orGeneration() Topology {
	if t.Queue == "" {
		return GenerationTopology()
	}
	return t
}
