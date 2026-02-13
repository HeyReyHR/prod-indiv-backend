package repository

type FeatureFlagRepository interface {
}

type ExperimentsRepository interface {
}

type IdempotencyRepository interface { //redis
}

type DecisionsRepository interface { //redis
}

type EventsRepository interface { //clickhouse
}

type GuardrailsRepository interface { //clickhouse
}

type MetricsRepository interface {
}
