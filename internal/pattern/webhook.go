package pattern

import (
	"fmt"
	"slices"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/naming"
)

// WebhookPattern provides webhook-dispatch capabilities on any entity.
type WebhookPattern struct{}

func (WebhookPattern) Name() string { return "webhook" }

// Requires: none — webhook is independent and can dispatch from any entity.

type deliveryStrategyConfig struct {
	MaxRetries          int    `json:"max_retries"`
	BackoffStrategy     string `json:"backoff_strategy"`
	BaseIntervalSeconds *int64 `json:"base_interval_seconds"`
	MaxIntervalSeconds  *int64 `json:"max_interval_seconds"`
	TimeoutSeconds      *int64 `json:"timeout_seconds"`
}

type deadLetterQueueConfig struct {
	Enabled           bool   `json:"enabled"`
	RetentionDays     *int64 `json:"retention_days"`
	MaxEntriesPerHost *int64 `json:"max_entries_per_host"`
}

type webhookConfig struct {
	EndpointURLMaxLength       *int64                 `json:"endpoint_url_max_length"`
	EventVersion               string                 `json:"event_version"`
	HMACAlgorithm              string                 `json:"hmac_algorithm"`
	SecretRotationIntervalDays *int64                 `json:"secret_rotation_interval_days"`
	AllowedEvents              []string               `json:"allowed_events"`
	DeliveryStrategy           deliveryStrategyConfig `json:"delivery_strategy"`
	DeadLetterQueue            deadLetterQueueConfig  `json:"dead_letter_queue"`
}

const (
	backoffExponential = "exponential"
	backoffFixed       = "fixed"
	backoffNone        = "none"
)

func defaultWebhookConfig() webhookConfig {
	return webhookConfig{
		EndpointURLMaxLength:       intPtr(2048),
		EventVersion:               "v1.0.0",
		HMACAlgorithm:              "HMAC-SHA256",
		SecretRotationIntervalDays: intPtr(90),
		DeliveryStrategy: deliveryStrategyConfig{
			MaxRetries:          3,
			BackoffStrategy:     backoffExponential,
			BaseIntervalSeconds: intPtr(1),
			MaxIntervalSeconds:  intPtr(60),
			TimeoutSeconds:      intPtr(5),
		},
	}
}

func intPtr(v int64) *int64 { return &v }

func (WebhookPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	defaultCfg := defaultWebhookConfig()
	var cfg webhookConfig
	if err := decodeParams("webhook", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}

	e := ctx.Entity.Name

	// Merge defaults for missing fields.
	if cfg.EndpointURLMaxLength == nil {
		cfg.EndpointURLMaxLength = defaultCfg.EndpointURLMaxLength
	}
	if cfg.EventVersion == "" {
		cfg.EventVersion = defaultCfg.EventVersion
	}
	if cfg.HMACAlgorithm == "" {
		cfg.HMACAlgorithm = defaultCfg.HMACAlgorithm
	}
	if cfg.SecretRotationIntervalDays == nil {
		cfg.SecretRotationIntervalDays = defaultCfg.SecretRotationIntervalDays
	}
	if cfg.DeliveryStrategy.BackoffStrategy == "" {
		cfg.DeliveryStrategy.BackoffStrategy = defaultCfg.DeliveryStrategy.BackoffStrategy
	}

	// --- validations ---
	if cfg.HMACAlgorithm != "HMAC-SHA256" {
		return capir.EntityCapabilities{}, patternDiagnostic("webhook", e, "PAT-WB-001",
			"hmac_algorithm must be HMAC-SHA256")
	}

	maxRetries := cfg.DeliveryStrategy.MaxRetries
	if maxRetries > 100 {
		return capir.EntityCapabilities{}, patternDiagnostic("webhook", e, "PAT-WB-003",
			"max_retries must be <= 100")
	}

	// PAT-WB-002: if max_retries >= 3 then DLQ must be enabled.
	if maxRetries >= 3 && !cfg.DeadLetterQueue.Enabled {
		return capir.EntityCapabilities{}, patternDiagnostic("webhook", e, "PAT-WB-002",
			"dead_letter_queue must be enabled when max_retries >= 3")
	}

	// Validate allowed_events (dedup + sort).
	events := cfg.AllowedEvents
	if events == nil {
		events = []string{"entity.created", "entity.updated", "entity.deleted"}
	}
	slices.Sort(events)
	events = slices.Compact(events)

	// Backoff strategy validation.
	switch cfg.DeliveryStrategy.BackoffStrategy {
	case "", backoffExponential, backoffFixed, backoffNone:
	default:
		return capir.EntityCapabilities{}, patternDiagnostic("webhook", e, "PAT-WB-000",
			fmt.Sprintf("backoff_strategy %q is not one of exponential|fixed|none", cfg.DeliveryStrategy.BackoffStrategy))
	}

	if !cfg.DeadLetterQueue.Enabled && maxRetries < 3 {
		// DLQ optional when retries < 3, keep it nil.
		cfg.DeadLetterQueue = deadLetterQueueConfig{}
	}

	var dlq *capir.WebhookDeadLetterQueue
	if cfg.DeadLetterQueue.Enabled {
		dlq = &capir.WebhookDeadLetterQueue{
			Enabled:           true,
			RetentionDays:     7,     // default
			MaxEntriesPerHost: 10000, // default
		}
		if cfg.DeadLetterQueue.RetentionDays != nil {
			dlq.RetentionDays = *cfg.DeadLetterQueue.RetentionDays
		}
		if cfg.DeadLetterQueue.MaxEntriesPerHost != nil {
			dlq.MaxEntriesPerHost = *cfg.DeadLetterQueue.MaxEntriesPerHost
		}
	}

	var endpoints []capir.WebhookCap
	endpoints = append(endpoints, capir.WebhookCap{
		Path:           "/" + naming.ToSnake(ctx.Entity.Name) + "/webhooks",
		DeliveryMethod: "POST",
		EventVersion:   cfg.EventVersion,
		HMACAlgorithm:  cfg.HMACAlgorithm,
		URLMaxLength:   *cfg.EndpointURLMaxLength,
		DeliveryStrategy: capir.DeliveryStrategyCap{
			MaxRetries:          int32(maxRetries),
			BackoffStrategy:     cfg.DeliveryStrategy.BackoffStrategy,
			BaseIntervalSeconds: int32OrDefault(cfg.DeliveryStrategy.BaseIntervalSeconds, 1),
			MaxIntervalSeconds:  int32OrDefault(cfg.DeliveryStrategy.MaxIntervalSeconds, 60),
			TimeoutSeconds:      int32OrDefault(cfg.DeliveryStrategy.TimeoutSeconds, 5),
		},
		DeadLetterQueue: dlq,
	})

	var sortedEvents []string
	for _, ev := range events {
		sortedEvents = append(sortedEvents, ev)
	}
	sort.Strings(sortedEvents)

	caps := capir.EntityCapabilities{
		Entity:               e,
		Patterns:             []string{"webhook"},
		WebhookEndpoints:     endpoints,
		AllowedWebhookEvents: sortedEvents,
	}
	var warn error
	baseInterval := int32OrDefault(cfg.DeliveryStrategy.BaseIntervalSeconds, 1)
	if baseInterval >= 1 && baseInterval <= 4 {
		warn = patternWarning("webhook", e, "PAT-WB-004",
			fmt.Sprintf("delivery_strategy.base_interval_seconds is %d; values below 5 may be unstable for network retries", baseInterval))
	}
	return caps, warn
}

func int32OrDefault(v *int64, def int32) int32 {
	if v == nil || *v == 0 {
		return def
	}
	d := int32(*v)
	if d < 0 {
		return -d
	}
	return d
}
