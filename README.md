# Green Tea GC vs Default GC Benchmark

Benchmark untuk membandingkan **Green Tea GC (Go 1.26)** vs **Classic Graph-Flood GC (Go 1.25)** menggunakan workload memory-constrained (192MB container, 80MiB GOMEMLIMIT).

Laporan lengkap per test:
- [RESULT-3.md](./RESULT-3.md) — Test #3 (latest)
- [RESULT-2.md](./RESULT-2.md) — Test #2
- [RESULT-1.md](./RESULT-1.md) — Test #1

## Environment

| Parameter | Green Tea GC | Default GC |
|---|---|---|
| Go Version | go1.26.3 | go1.25.10 |
| Container Memory | 192M | 192M |
| GOMEMLIMIT | 80MiB | 80MiB |
| GOGC | 100 | 100 |
| GOMAXPROCS | 2 | 2 |

## Workload

- k6 constant-arrival-rate: **5 req/s** per container
- `GET /api/alloc`: 4MB alloc per request (4 goroutines × 1MB)
- Live pool: 30,000 persistent objects (~4MB) — memaksa GC scan setiap cycle
- Object size: 128 bytes

## Summary Across Tests

| Metric | Test #1 | Test #2 | Test #3 | **Konsisten** |
|---|---|---|---|---|
| GC CPU % | -18.0% | -19.2% | -18.9% | **~19%** |
| GC Time/Cycle | -14.3% | -20.3% | -19.0% | **~18%** |
| Total GC Time | -12.2% | -20.0% | -16.0% | **~16%** |
| GC Pause p50 | -27.2% | -11.5% | -7.0% | volatile |
| Runtime Overhead | +0.27MB | +0.27MB | +0.34MB | negligible |

## Key Findings

1. **Green Tea GC 18-20% lebih hemat CPU untuk GC** (GC CPU% metric)
2. **GC cycle count identik** (~2,000/cycle) — perbedaan murni dari efisiensi scanning per cycle
3. **Tidak ada runtime overhead signifikan** (+0.27MB sys_bytes)
4. **Green Tea mempertahankan heap lebih kecil** (~1.4MB avg)
5. Sesuai klaim blog Go (10-40% range), angka kita berada di **lower-mid range**

## Project Structure

```
.
├── cmd/gtgc/          # Green Tea GC server entry (port :8080)
├── cmd/gc-prev/       # Default GC server entry (port :8081)
├── internal/server/   # Shared server logic + Prometheus metrics
├── Dockerfile.gtgc    # Go 1.26 build
├── Dockerfile.default # Go 1.25 build
├── docker-compose.yml # Container config
├── prometheus.yml     # Prometheus scrape config
├── k6-loadtest.js     # k6 load test script
├── RESULT-1.md        # Test #1 report
├── RESULT-2.md        # Test #2 report
└── RESULT-3.md        # Test #3 report
```

## Quick Start

```bash
# Start containers
docker compose up --build -d

# Run load test (~10 min)
k6 run k6-loadtest.js

# Query Prometheus (GC CPU %)
# http://localhost:9090/graph
rate(go_gc_duration_seconds_sum{job="green-tea-gc"}[1m])
  / rate(process_cpu_seconds_total{job="green-tea-gc"}[1m]) * 100
```

## Reference

- [Green Tea GC Blog Post](https://go.dev/blog/greenteagc) — Go 1.26 GC improvement (page-based scanning, 10-40% CPU reduction)
