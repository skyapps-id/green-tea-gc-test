package server

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

const (
	nodeSize        = 128
	livePoolSize    = 30_000
	allocGoroutines = 4
)

type node struct {
	padding [nodeSize]byte
}

type Config struct {
	Port   string
	GCMode string
	GOGC   int
}

type Server struct {
	config     Config
	livePool   []*node
	allocTotal atomic.Int64
	reqTotal   atomic.Int64
}

func New(cfg Config) *Server {
	s := &Server{config: cfg}
	s.initLivePool()
	return s
}

func (s *Server) initLivePool() {
	s.livePool = make([]*node, livePoolSize)
	log.Printf("[%s] Building live pool: %d nodes (~%dMB)...", s.config.GCMode, livePoolSize, (livePoolSize*nodeSize)/(1024*1024))

	var wg sync.WaitGroup
	batch := 5000
	for i := 0; i < livePoolSize; i += batch {
		end := i + batch
		if end > livePoolSize {
			end = livePoolSize
		}
		wg.Add(1)
		go func(start, end int) {
			defer wg.Done()
			for j := start; j < end; j++ {
				n := &node{}
				for k := range n.padding {
					n.padding[k] = byte(j & 0xFF)
				}
				s.livePool[j] = n
			}
		}(i, end)
	}
	wg.Wait()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	log.Printf("[%s] Live pool ready: heap_alloc=%dMB", s.config.GCMode, m.Alloc/(1024*1024))
}

func (s *Server) Start() {
	mux := http.NewServeMux()
	mux.Handle("/metrics", s.metricsHandler())
	mux.HandleFunc("/api/alloc", s.allocHandler())
	mux.HandleFunc("/api/info", s.infoHandler())

	s.printBanner()
	log.Printf("[%s] Server berjalan di port %s", s.config.GCMode, s.config.Port)
	if err := http.ListenAndServe(s.config.Port, mux); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}

func (s *Server) metricsHandler() http.Handler {
	handler, err := prometheusHandler()
	if err != nil {
		log.Printf("Prometheus handler error: %v, using noop", err)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		})
	}
	return handler
}

func (s *Server) allocHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.reqTotal.Add(1)

		var wg sync.WaitGroup
		for i := 0; i < allocGoroutines; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				data := make([]byte, 1024*1024)
				for j := range data {
					data[j] = 1
				}
				s.allocTotal.Add(int64(len(data)))
				_ = data[500000]
			}()
		}

		idx := rand.Intn(livePoolSize)
		if n := s.livePool[idx]; n != nil {
			n.padding[0] = byte(time.Now().UnixNano())
		}

		wg.Wait()

		var m runtime.MemStats
		runtime.ReadMemStats(&m)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"gc_mode":      s.config.GCMode,
			"alloc_mb":     allocGoroutines,
			"live_pool":    livePoolSize,
			"heap_alloc":   m.Alloc,
			"heap_sys":     m.Sys,
			"heap_objects": m.HeapObjects,
			"gc_cycles":    m.NumGC,
			"total_alloc":  s.allocTotal.Load(),
			"total_req":    s.reqTotal.Load(),
		})
	}
}

func (s *Server) infoHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		gogc := debug.SetGCPercent(-1)
		debug.SetGCPercent(gogc)

		var goexperiment string
		if env := os.Getenv("GOEXPERIMENT"); env != "" {
			goexperiment = env
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"gc_mode":      s.config.GCMode,
			"go_version":   runtime.Version(),
			"gogc":         gogc,
			"gomaxprocs":   runtime.GOMAXPROCS(0),
			"goexperiment": goexperiment,
			"goarch":       runtime.GOARCH,
			"live_pool":    livePoolSize,
			"total_alloc":  s.allocTotal.Load(),
			"total_req":    s.reqTotal.Load(),
		})
	}
}

func (s *Server) printBanner() {
	fmt.Println()
	fmt.Println("╔═══════════════════════════════════════════════════════╗")
	fmt.Printf("║  %-51s║\n", s.config.GCMode)
	fmt.Println("╠═══════════════════════════════════════════════════════╣")
	fmt.Printf("║  Port:       %-40s ║\n", s.config.Port)
	fmt.Printf("║  GOGC:       %-40d ║\n", s.config.GOGC)
	fmt.Printf("║  GOMAXPROCS: %-40d ║\n", runtime.GOMAXPROCS(0))
	fmt.Printf("║  Go Version: %-40s ║\n", runtime.Version())
	fmt.Printf("║  Live Pool:  %-40s ║\n", fmt.Sprintf("%d nodes (~%dMB)", livePoolSize, (livePoolSize*nodeSize)/(1024*1024)))
	fmt.Printf("║  Alloc/Req:  %-40s ║\n", fmt.Sprintf("%dMB (%d goroutines)", allocGoroutines, allocGoroutines))
	fmt.Println("╠═══════════════════════════════════════════════════════╣")
	fmt.Println("║  Endpoints:                                          ║")
	fmt.Printf("║    GET  /api/alloc        Alloc 8MB + touch live pool     ║\n")
	fmt.Printf("║    GET  /metrics         Prometheus metrics             ║\n")
	fmt.Printf("║    GET  /api/info        Info GC config                ║\n")
	fmt.Println("╚═══════════════════════════════════════════════════════╝")
	fmt.Println()
}
