package metrics

import "github.com/prometheus/client_golang/prometheus"

type Metrics struct {
	// Counters
	BlocksProcessed prometheus.Counter
	LogsFetched prometheus.Counter
	EventsDecoded prometheus.Counter
	EventsInserted prometheus.Counter

	ReorgsDetected prometheus.Counter
	RollbackBlocks prometheus.Counter
	RollbackEvents prometheus.Counter

	Errors *prometheus.CounterVec

	// Gauge
	ChainHeadBlock prometheus.Gauge
	ActiveWorkers prometheus.Gauge
	SyncLagBlocks *prometheus.GaugeVec
	LastProcessedBlock *prometheus.GaugeVec

	// Histograms
	BatchDuration *prometheus.HistogramVec
	RPCDuration *prometheus.HistogramVec
	DBDuration *prometheus.HistogramVec
	DecodeDuration prometheus.Histogram
}

type Options struct {
	Namespace string
	EnablePerContract bool
}

func New(opts Options) *Metrics {
	ns := opts.Namespace
	if ns == "" {
		ns = "ethindexer"
	}

	m := &Metrics {
		BlocksProcessed: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: ns, Name: "blocks_processed_total", Help: "Total blocks processed",
		}),
		LogsFetched: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: ns, Name: "logs_fetched_total", Help: "Total logs fetched from RPC",
		}),
		EventsDecoded: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: ns, Name: "evnets_decoded_total", Help: "Total logs successfully decoded",
		}),
		EventsInserted: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: ns, Name: "events_inserted_total", Help: "Total decoded events inserted into DB",
		}),
		ReorgsDetected: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: ns, Name: "reorgs_detected_total", Help: "Total reorgs detected",
		}),
		RollbackBlocks: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: ns, Name: "rollback_blocks_total", Help: "Total blocks rolled back",
		}),
		RollbackEvents: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: ns, Name: "rollback_events_total", Help: "Total events rolled back",
		}),
		Errors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: ns, Name: "errors_total", Help: "Total error by component and op",
		}, []string{"component", "op"}),
		ChainHeadBlock: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: ns, Name: "chain_head_block", Help: "Latest chain head block number",
		}),
		ActiveWorkers: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: ns, Name: "active_workers", Help: "Number of aactive sync workers",
		}),
		RPCDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: ns, Name: "rpc_duration_seconds", Help: "RPC call duration in seconds by method",
			Buckets: prometheus.DefBuckets,
		}, []string{"method"}),
		DBDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: ns, Name: "db_duration_seconds", Help: "DB query duration in seconds by query",
			Buckets: prometheus.DefBuckets,
		}, []string{"query"}),
		DecodeDuration: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace: ns, Name: "decode_duration", Help: "Log decode duration in seconds",
			Buckets: prometheus.DefBuckets,
		}),
	}

	if opts.EnablePerContract {
		m.SyncLagBlocks = prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: ns, Name: "sync_lag_blocks", Help: "Sync lag in blocks by contract",
		}, []string{"contract"})
		m.LastProcessedBlock = prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: ns, Name: "last_processed_blocks", Help: "Last processed block by contract",
		}, []string{"contract"})
		m.BatchDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: ns, Name: "batch_duration_seconds", Help: "Batch sync duration in seconds by contract",
			Buckets: prometheus.DefBuckets,
		}, []string{"contract"})
	} else {
		m.BatchDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: ns, Name: "batch_duration_seconds", Help: "Batch sync duration in seconds",
			Buckets: prometheus.DefBuckets,
		}, []string{})
	}

	prometheus.MustRegister(
		m.BlocksProcessed,
		m.LogsFetched,
		m.EventsDecoded,
		m.EventsInserted,
		m.ReorgsDetected,
		m.RollbackBlocks,
		m.RollbackEvents,
		m.Errors,
		m.ChainHeadBlock,
		m.ActiveWorkers,
		m.RPCDuration,
		m.DBDuration,
		m.DecodeDuration,
		m.BatchDuration,
	)

	if opts.EnablePerContract {
		prometheus.MustRegister(m.SyncLagBlocks, m.LastProcessedBlock)
	}

	return m
}