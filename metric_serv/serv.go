package metric_serv

import (
	"fmt"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func RunServer(metricPort uint16, exitChan chan error) {
	http.Handle("/metrics", promhttp.Handler())
	err := http.ListenAndServe(fmt.Sprintf(":%d", metricPort), nil)
	exitChan <- err
}
