package observability

import (
	"net/http"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type JobEvent struct {
	Job       string
	GameMode  string
	Trigger   string
	Result    string
	Duration  time.Duration
	Attempts  int
	BoardDate time.Time
}

type JobObserver interface {
	ObserveJobAttempt(job, gameMode, trigger string)
	ObserveJobResult(JobEvent)
}

type Metrics struct {
	registry *prometheus.Registry

	HTTPRequests         *prometheus.CounterVec
	HTTPDuration         *prometheus.HistogramVec
	HTTPInFlight         prometheus.Gauge
	Guesses              *prometheus.CounterVec
	Validations          *prometheus.CounterVec
	BoardGenerationTotal *prometheus.CounterVec
	BoardGenerationTime  *prometheus.HistogramVec
	BoardGenerationTries *prometheus.HistogramVec
	JobAttempts          *prometheus.CounterVec
	CacheOperations      *prometheus.CounterVec
	DependencyStatus     *prometheus.GaugeVec
	JobLastSuccess       *prometheus.GaugeVec
	LastBoardGenerated   *prometheus.GaugeVec
}

func NewMetrics(service string) *Metrics {
	if strings.TrimSpace(service) == "" {
		service = "geobingo"
	}

	registry := prometheus.NewRegistry()
	registerer := prometheus.WrapRegistererWith(prometheus.Labels{"service": service}, registry)
	registerer.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	m := &Metrics{
		registry: registry,
		HTTPRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "geobingo", Subsystem: "http", Name: "requests_total",
			Help: "Total de requisições HTTP processadas.",
		}, []string{"route", "method", "status"}),
		HTTPDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "geobingo", Subsystem: "http", Name: "request_duration_seconds",
			Help:    "Duração das requisições HTTP em segundos.",
			Buckets: prometheus.DefBuckets,
		}, []string{"route", "method"}),
		HTTPInFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "geobingo", Subsystem: "http", Name: "in_flight_requests",
			Help: "Requisições HTTP atualmente em processamento.",
		}),
		Guesses: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "geobingo", Name: "guesses_total",
			Help: "Palpites processados.",
		}, []string{"game_mode", "result"}),
		Validations: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "geobingo", Name: "board_validations_total",
			Help: "Validações completas de tabuleiro processadas.",
		}, []string{"game_mode", "result"}),
		BoardGenerationTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "geobingo", Name: "board_generation_total",
			Help: "Execuções de geração de tabuleiro.",
		}, []string{"game_mode", "trigger", "result"}),
		BoardGenerationTime: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "geobingo", Name: "board_generation_duration_seconds",
			Help:    "Duração da geração de tabuleiros em segundos.",
			Buckets: prometheus.DefBuckets,
		}, []string{"game_mode", "trigger"}),
		BoardGenerationTries: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "geobingo", Name: "board_generation_attempts",
			Help:    "Quantidade de tentativas usadas para gerar um tabuleiro.",
			Buckets: []float64{1, 2, 3, 5, 10},
		}, []string{"game_mode", "trigger"}),
		JobAttempts: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "geobingo", Name: "job_attempts_total",
			Help: "Tentativas individuais de jobs.",
		}, []string{"job", "game_mode", "trigger"}),
		CacheOperations: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "geobingo", Name: "cache_operations_total",
			Help: "Operações realizadas no cache.",
		}, []string{"operation", "outcome"}),
		DependencyStatus: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "geobingo", Name: "dependency_status",
			Help: "Estado observado das dependências; 1 indica disponível.",
		}, []string{"dependency"}),
		JobLastSuccess: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "geobingo", Name: "job_last_success_unixtime",
			Help: "Timestamp Unix da última execução bem-sucedida de um job.",
		}, []string{"job", "game_mode"}),
		LastBoardGenerated: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "geobingo", Name: "board_last_generated_date_unixtime",
			Help: "Data do último tabuleiro gerado, representada como Unix time.",
		}, []string{"game_mode"}),
	}

	registerer.MustRegister(
		m.HTTPRequests,
		m.HTTPDuration,
		m.HTTPInFlight,
		m.Guesses,
		m.Validations,
		m.BoardGenerationTotal,
		m.BoardGenerationTime,
		m.BoardGenerationTries,
		m.JobAttempts,
		m.CacheOperations,
		m.DependencyStatus,
		m.JobLastSuccess,
		m.LastBoardGenerated,
	)
	return m
}

func (m *Metrics) Handler() http.Handler {
	if m == nil || m.registry == nil {
		return promhttp.Handler()
	}
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{EnableOpenMetrics: true})
}

func (m *Metrics) ObserveGuess(gameMode, result string) {
	if m == nil {
		return
	}
	m.Guesses.WithLabelValues(metricGameMode(gameMode), result).Inc()
}

func (m *Metrics) ObserveValidation(gameMode, result string) {
	if m == nil {
		return
	}
	m.Validations.WithLabelValues(metricGameMode(gameMode), result).Inc()
}

func (m *Metrics) ObserveCache(operation, outcome string) {
	if m == nil {
		return
	}
	m.CacheOperations.WithLabelValues(operation, outcome).Inc()
}

func (m *Metrics) SetDependency(name string, available bool) {
	if m == nil {
		return
	}
	value := float64(0)
	if available {
		value = 1
	}
	m.DependencyStatus.WithLabelValues(name).Set(value)
}

func (m *Metrics) ObserveJobAttempt(job, gameMode, trigger string) {
	if m == nil {
		return
	}
	m.JobAttempts.WithLabelValues(job, metricGameMode(gameMode), trigger).Inc()
}

func (m *Metrics) ObserveJobResult(event JobEvent) {
	if m == nil {
		return
	}
	gameMode := metricGameMode(event.GameMode)
	m.BoardGenerationTotal.WithLabelValues(gameMode, event.Trigger, event.Result).Inc()
	m.BoardGenerationTime.WithLabelValues(gameMode, event.Trigger).Observe(event.Duration.Seconds())
	m.BoardGenerationTries.WithLabelValues(gameMode, event.Trigger).Observe(float64(event.Attempts))
	if event.Result == "success" {
		now := time.Now().Unix()
		m.JobLastSuccess.WithLabelValues(event.Job, gameMode).Set(float64(now))
		if !event.BoardDate.IsZero() {
			m.LastBoardGenerated.WithLabelValues(gameMode).Set(float64(event.BoardDate.Unix()))
		}
	}
}

func metricGameMode(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "geography" || value == "football_brasileirao" || value == "football_conmebol" {
		return value
	}
	return "other"
}
