package metrics

import (
	"context"
	"fmt"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"net/http"
	"os"
	"strings"
)

var appName = strings.ReplaceAll(os.Getenv("APP_NAME"), "-", "_")

var (
	ProducedMessages = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: fmt.Sprintf("%s_produced_messages", appName),
		Help: "Amount of produced messages",
	})
)

func Run(ctx context.Context, port string) error {
	// Create a new registry
	reg := prometheus.NewRegistry()

	http.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))

	reg.MustRegister(
		ProducedMessages,
	)

	errChan := make(chan error)
	go func() {
		errChan <- http.ListenAndServe(fmt.Sprintf(":%s", port), nil)
	}()

	select {
	case <-ctx.Done():
		return nil
	case err := <-errChan:
		return err
	}
}
