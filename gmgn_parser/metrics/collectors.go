package metrics

import (
	"fmt"

	"github.com/prometheus/client_golang/prometheus"
	// Corrected import path
)

type Collectors struct {
	CodeError          *prometheus.CounterVec
	MissingField       *prometheus.CounterVec
	ChangedFieldType   *prometheus.CounterVec
	ResponseError      *prometheus.CounterVec
	TotalRequests      *prometheus.CounterVec
	ResponseCodes      *prometheus.CounterVec
	ResponseTime       *prometheus.HistogramVec
	ProxyRequests      *prometheus.CounterVec
	ProcessingDuration *prometheus.HistogramVec
	RequestDuration    *prometheus.HistogramVec
	PageInitDuration   *prometheus.HistogramVec
}

// 0 - ok,
// failed to connect to gmgn/api -1,
// failed to eval. js script -2
func (c *Collectors) ProxyRequestsInc(proxyID int, statusCode, method string) {
	if proxyID == 0 || statusCode == "" || method == "" {
		return
	}
	c.ProxyRequests.WithLabelValues(fmt.Sprintf("%d", proxyID), statusCode, method).Inc()
}
func (c *Collectors) CodeErrorInc(source, code string) {
	if source == "" || code == "" {
		return
	}
	c.CodeError.WithLabelValues(source, code).Inc()
}

func (c *Collectors) MissingFieldInc(source, field string) {
	if source == "" || field == "" {
		return
	}
	c.MissingField.WithLabelValues(source, field).Inc()
}

func (c *Collectors) ChangedFieldTypeInc(source, field string) {
	if source == "" || field == "" {
		return
	}
	c.ChangedFieldType.WithLabelValues(source, field).Inc()
}

func (c *Collectors) ResponseErrorInc(source, statusCode string) {
	if source == "" || statusCode == "" {
		return
	}
	c.ResponseError.WithLabelValues(source, statusCode).Inc()
}

func (c *Collectors) TotalRequestsInc(source string) {
	if source == "" {
		return
	}
	c.TotalRequests.WithLabelValues(source).Inc()
}

// failed to connect to gmgn/api -1
// failed to eval. js script -2
func (c *Collectors) ResponseCodesInc(source, statusCode, method string) {
	if source == "" || statusCode == "" || method == "" {
		return
	}
	c.ResponseCodes.WithLabelValues(source, statusCode, method).Inc()
}

func (c *Collectors) ResponseTimeObserve(source string, duration float64) {
	if source == "" {
		return
	}
	c.ResponseTime.WithLabelValues(source).Observe(duration)
}

func (c *Collectors) PageInitDurationObserve(duration float64) {
	c.PageInitDuration.WithLabelValues().Observe(duration)
}

func (c *Collectors) ProcessingDurationObserve(statusCode, method string, duration float64) {

	c.ProcessingDuration.WithLabelValues(statusCode, method).Observe(duration)
}
func (c *Collectors) RequestDurationObserve(proxyID, retriesNum int, statusCode, method string, duration float64) {

	c.RequestDuration.WithLabelValues(fmt.Sprintf("%d", proxyID), fmt.Sprintf("%d", retriesNum), statusCode, method).Observe(duration)
}

var CollectorsInstance = &Collectors{
	CodeError: prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gmgn_parser_code_error_total",
			Help: "Total number of code errors encountered.",
		},
		[]string{"source", "code"}, // Corrected label
	),
	MissingField: prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gmgn_parser_missing_field_total",
			Help: "Total number of missing fields in responses.",
		},
		[]string{"source", "field"}, // Corrected label
	),
	ChangedFieldType: prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gmgn_parser_changed_field_type_total",
			Help: "Total number of times a field type has changed.",
		},
		[]string{"source", "field"}, // Corrected label
	),
	ResponseError: prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gmgn_parser_response_error_total",
			Help: "Total number of response errors encountered. \n-1 - error at gmgn loading [GoTo]\n -2 - error at js evaluating [eval]",
		},
		[]string{"source", "status_code"}, // Corrected label
	),
	TotalRequests: prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gmgn_parser_total_requests_total",
			Help: "Total number of incoming requests.",
		},
		[]string{"source"},
	),
	ResponseCodes: prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gmgn_parser_response_codes_total",
			Help: "Total number of responses by status code.",
		},
		[]string{"source", "status_code", "method"},
	),
	ResponseTime: prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gmgn_parser_response_time_seconds",
			Help:    "Response time for successful requests in seconds.",
			Buckets: prometheus.DefBuckets, // Можете настроить под свои нужды
		},
		[]string{"source"},
	),
	ProxyRequests: prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gmgn_parser_proxy_requests_total",
			Help: "Total number of proxy requests.",
		},
		[]string{"proxy_id", "status_code", "method"},
	),
	ProcessingDuration: prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gmgn_parser_processing_duration_seconds",
			Help:    "parse task - from start of the task processing till task result producing to kafka.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"status_code", "method"},
	),
	RequestDuration: prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gmgn_parser_request_duration_seconds",
			Help:    "Duration of gmgn request in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"proxy_id", "retries_num", "status_code", "method"},
	),
	PageInitDuration: prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gmgn_parser_page_init_duration_seconds",
			Help:    "Duration of playwrite page initialization in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{},
	),
}

func init() {
	prometheus.MustRegister(CollectorsInstance.CodeError)
	prometheus.MustRegister(CollectorsInstance.MissingField)
	prometheus.MustRegister(CollectorsInstance.ChangedFieldType)
	prometheus.MustRegister(CollectorsInstance.ResponseError)
	prometheus.MustRegister(CollectorsInstance.TotalRequests)
	prometheus.MustRegister(CollectorsInstance.ResponseCodes)
	prometheus.MustRegister(CollectorsInstance.ResponseTime)
	prometheus.MustRegister(CollectorsInstance.ProxyRequests)
	prometheus.MustRegister(CollectorsInstance.ProcessingDuration)
	prometheus.MustRegister(CollectorsInstance.RequestDuration)
	prometheus.MustRegister(CollectorsInstance.PageInitDuration)
}
