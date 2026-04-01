package metrics

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/gofiber/fiber/v2/utils"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"go.opentelemetry.io/otel/trace"
)

// FiberPrometheus ...
type FiberPrometheus struct {
	gatherer          prometheus.Gatherer
	up                *prometheus.GaugeVec
	requestsTotal     *prometheus.CounterVec
	requestDuration   *prometheus.HistogramVec
	requestInFlight   *prometheus.GaugeVec
	defaultURL        string
	skipPaths         map[string]bool
	ignoreStatusCodes map[int]bool
	registeredRoutes  map[string]struct{}
	routesOnce        sync.Once
}

func create(registry prometheus.Registerer, serviceName, subsystem string, labels map[string]string) *FiberPrometheus {
	if registry == nil {
		registry = prometheus.NewRegistry()
	}

	constLabels := make(prometheus.Labels)
	if serviceName != "" {
		constLabels["service"] = serviceName
	}
	for label, value := range labels {
		constLabels[label] = value
	}

	namespace := os.Getenv("POD_NAMESPACE")
	if namespace == "" {
		namespace = "default"
	}
	instance := os.Getenv("POD")
	if instance == "" {
		instance = os.Getenv("HOSTNAME")
	}

	up := promauto.With(registry).NewGaugeVec(prometheus.GaugeOpts{
		Name:        prometheus.BuildFQName(namespace, subsystem, "up"),
		Help:        "Always 1 if the process is running, otherwise 0.",
		ConstLabels: constLabels,
	}, []string{"instance", "namespace"})
	up.WithLabelValues(instance, namespace).Set(1)

	counter := promauto.With(registry).NewCounterVec(
		prometheus.CounterOpts{
			Name:        prometheus.BuildFQName(namespace, subsystem, "requests_total"),
			Help:        "Count all http requests by status code, method and path.",
			ConstLabels: constLabels,
		},
		[]string{"status_code", "method", "path"},
	)

	histogram := promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
		Name:        prometheus.BuildFQName(namespace, subsystem, "request_duration_seconds"),
		Help:        "Duration of all HTTP requests by status code, method and path.",
		ConstLabels: constLabels,
		Buckets:     prometheus.DefBuckets,
	},
		[]string{"status_code", "method", "path"},
	)

	gauge := promauto.With(registry).NewGaugeVec(prometheus.GaugeOpts{
		Name:        prometheus.BuildFQName(namespace, subsystem, "requests_in_progress_total"),
		Help:        "All the requests in progress",
		ConstLabels: constLabels,
	}, []string{"method"})

	// If the registerer is also a gatherer, use it, falling back to the
	// DefaultGatherer.
	gatherer, ok := registry.(prometheus.Gatherer)
	if !ok {
		gatherer = prometheus.DefaultGatherer
	}

	return &FiberPrometheus{
		gatherer:        gatherer,
		up:              up,
		requestsTotal:   counter,
		requestDuration: histogram,
		requestInFlight: gauge,
		defaultURL:      "/metrics",
	}
}

// New creates a new instance of FiberPrometheus middleware
// serviceName is available as a const label
func New(serviceName string) *FiberPrometheus {
	return create(nil, serviceName, "http", nil)
}

// NewWith creates a new instance of FiberPrometheus middleware but with an ability
// to pass namespace and a custom subsystem
// Here serviceName is created as a constant-label for the metrics
// Namespace, subsystem get prefixed to the metrics.
//
// For e.g. namespace = "my_app", subsystem = "http" then metrics would be
// `my_app_http_requests_total{...,service= "serviceName"}`
func NewWith(serviceName, subsystem string) *FiberPrometheus {
	return create(nil, serviceName, subsystem, nil)
}

// NewWithLabels creates a new instance of FiberPrometheus middleware but with an ability
// to pass namespace and a custom subsystem
// Here labels are created as a constant-labels for the metrics
// Namespace, subsystem get prefixed to the metrics.
//
// For e.g. namespace = "my_app", subsystem = "http" and labels = map[string]string{"key1": "value1", "key2":"value2"}
// then then metrics would become
// `my_app_http_requests_total{...,key1= "value1", key2= "value2" }`
func NewWithLabels(labels map[string]string, subsystem string) *FiberPrometheus {
	return create(nil, "", subsystem, labels)
}

// NewWithRegistry creates a new instance of FiberPrometheus middleware but with an ability
// to pass a custom registry, serviceName, namespace, subsystem and labels
// Here labels are created as a constant-labels for the metrics
// Namespace, subsystem get prefixed to the metrics.
//
// For e.g. namespace = "my_app", subsystem = "http" and labels = map[string]string{"key1": "value1", "key2":"value2"}
// then then metrics would become
// `my_app_http_requests_total{...,key1= "value1", key2= "value2" }`
func NewWithRegistry(registry prometheus.Registerer, serviceName, subsystem string, labels map[string]string) *FiberPrometheus {
	return create(registry, serviceName, subsystem, labels)
}

// NewWithDefaultRegistry creates a new instance of FiberPrometheus middleware using the default prometheus registry
func NewWithDefaultRegistry(serviceName string) *FiberPrometheus {
	return create(prometheus.DefaultRegisterer, serviceName, "http", nil)
}

// RegisterAt will register the prometheus handler at a given URL
func (ps *FiberPrometheus) RegisterAt(app fiber.Router, url string, handlers ...fiber.Handler) {
	ps.defaultURL = url

	h := append(handlers, adaptor.HTTPHandler(promhttp.HandlerFor(ps.gatherer, promhttp.HandlerOpts{
		EnableOpenMetrics: true,
	})))
	app.Get(ps.defaultURL, h...)
}

// SetSkipPaths allows to set the paths that should be skipped from the metrics
func (ps *FiberPrometheus) SetSkipPaths(paths []string) {
	if ps.skipPaths == nil {
		ps.skipPaths = make(map[string]bool)
	}
	for _, path := range paths {
		ps.skipPaths[path] = true
	}
}

// SetIgnoreStatusCodes allows ignoring specific status codes from being recorded in metrics
func (ps *FiberPrometheus) SetIgnoreStatusCodes(codes []int) {
	if ps.ignoreStatusCodes == nil {
		ps.ignoreStatusCodes = make(map[int]bool)
	}
	for _, code := range codes {
		ps.ignoreStatusCodes[code] = true
	}
}

// Middleware is the actual default middleware implementation
func (ps *FiberPrometheus) Middleware(ctx *fiber.Ctx) error {
	// Retrieve the request method
	method := utils.CopyString(ctx.Method())

	// Increment the in-flight gauge
	ps.requestInFlight.WithLabelValues(method).Inc()
	defer func() {
		ps.requestInFlight.WithLabelValues(method).Dec()
	}()

	// Start metrics timer
	start := time.Now()

	// Continue stack
	err := ctx.Next()

	// Get the route path
	routePath := utils.CopyString(ctx.Route().Path)

	// If the route path is empty, use the current path
	if routePath == "/" {
		routePath = utils.CopyString(ctx.Path())
	}

	// Normalize the path
	if routePath != "" && routePath != "/" {
		routePath = normalizePath(routePath)
	}

	// Build registered routes map once
	ps.routesOnce.Do(func() {
		ps.registeredRoutes = make(map[string]struct{})
		for _, r := range ctx.App().GetRoutes(true) {
			p := r.Path
			if p != "" && p != "/" {
				p = normalizePath(p)
			}
			ps.registeredRoutes[r.Method+" "+p] = struct{}{}
		}
	})

	// Skip metrics for routes that are not registered
	if _, ok := ps.registeredRoutes[method+" "+routePath]; !ok {
		return err
	}

	// Check if the normalized path should be skipped
	if ps.skipPaths[routePath] {
		return nil
	}

	// Determine status code from stack
	status := fiber.StatusInternalServerError
	if err != nil {
		if e, ok := err.(*fiber.Error); ok {
			status = e.Code
		}
	} else {
		status = ctx.Response().StatusCode()
	}

	// Convert status code to string
	statusCode := strconv.Itoa(status)

	// Skip metrics for ignored status codes
	if ps.ignoreStatusCodes[status] {
		return err
	}

	// Update metrics
	ps.requestsTotal.WithLabelValues(statusCode, method, routePath).Inc()

	// Observe the Request Duration
	elapsed := float64(time.Since(start).Nanoseconds()) / 1e9

	traceID := trace.SpanContextFromContext(ctx.UserContext()).TraceID()
	histogram := ps.requestDuration.WithLabelValues(statusCode, method, routePath)

	if traceID.IsValid() {
		if histogramExemplar, ok := histogram.(prometheus.ExemplarObserver); ok {
			histogramExemplar.ObserveWithExemplar(elapsed, prometheus.Labels{"traceID": traceID.String()})
		}

		return err
	}

	histogram.Observe(elapsed)

	return err
}

// normalizePath will remove the trailing slash from the route path
func normalizePath(routePath string) string {
	normalized := strings.TrimRight(routePath, "/")
	if normalized == "" {
		return "/"
	}
	return normalized
}
