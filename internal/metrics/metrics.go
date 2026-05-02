package metrics

import "github.com/prometheus/client_golang/prometheus"

var Orders = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "inventory_orders_total",
		Help: "Total number of inventory order events by status",
	},
	[]string{"status"},
)

func Init() {
	prometheus.MustRegister(Orders)
}
