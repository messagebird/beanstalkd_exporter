package main

import (
	"flag"
	"net/http"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	address            = flag.String("beanstalkd.address", "localhost:11300", "Beanstalkd server address")
	connectionTimeout  = flag.Duration("beanstalkd.connection-timeout", 0, "Timeout value for tcp connection to Beanstalkd")
	logLevel           = flag.String("log.level", "warning", "The log level.")
	mappingConfig      = flag.String("mapping-config", "", "A file that describes a mapping of tube names.")
	sleepBetweenStats  = flag.Int("sleep-between-tube-stats", 5000, "The number of milliseconds to sleep between tube stats.")
	numTubeStatWorkers = flag.Int("num-tube-stat-workers", 1, "The number of concurrent workers to use to fetch tube stats.")
	listenAddress      = flag.String("web.listen-address", ":8080", "Address to listen on for web interface and telemetry.")
	metricsPath        = flag.String("web.telemetry-path", "/metrics", "Path under which to expose metrics.")
)

var (
	mapper   *tubeMapper
	registry *prometheus.Registry
)

func watchConfig(fileName string, mapper *tubeMapper) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}

	// Watch the directory instead of the file itself: editors and config
	// management often replace the file (rename/create), which would drop a
	// watch placed directly on the file.
	cleanName := filepath.Clean(fileName)
	err = watcher.Add(filepath.Dir(cleanName))
	if err != nil {
		log.Fatal(err)
	}

	for {
		select {
		case ev, ok := <-watcher.Events:
			if !ok {
				return
			}
			if filepath.Clean(ev.Name) != cleanName || !ev.Has(fsnotify.Write|fsnotify.Create) {
				continue
			}
			log.Warnf("Config file changed (%s), attempting reload", ev)
			err = mapper.initFromFile(fileName)
			if err != nil {
				log.Errorf("Error reloading config: %v", err)
				mapper.configLoadsMetric.WithLabelValues("failure").Inc()
			} else {
				log.Warn("Config reloaded successfully")
				mapper.configLoadsMetric.WithLabelValues("success").Inc()
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Errorf("Error watching config: %v", err)
		}
	}
}

func main() {
	flag.Parse()

	if err := log.SetLevel(*logLevel); err != nil {
		log.Warnf("%v, keeping default level", err)
	}

	mapper = newTubeMapper()
	if *mappingConfig != "" {
		err := mapper.initFromFile(*mappingConfig)
		if err != nil {
			log.Fatal("Error loading mapping config:", err)
		}
		go watchConfig(*mappingConfig, mapper)
	}
	exporter := NewExporter(*address)
	exporter.SetConnectionTimeout(*connectionTimeout)
	registry = prometheus.NewRegistry()
	registry.MustRegister(exporter)

	http.Handle(*metricsPath, promhttp.HandlerFor(
		registry,
		promhttp.HandlerOpts{ErrorHandling: promhttp.ContinueOnError},
	))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`
			<html>
              <head><title>Beanstalkd Exporter</title></head>
              <body>
                <h1>Beanstalkd Exporter</h1>
                <p><a href='` + *metricsPath + `'>Metrics</a></p>
              </body>
            </html>
		`),
		)
	})

	log.Warnf("Listening on port %s .", *listenAddress)
	log.Fatal(http.ListenAndServe(*listenAddress, nil))
}
