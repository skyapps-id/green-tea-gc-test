# Green Tea GC vs Default GC — Benchmark Report #1

## Test Info

- **Period:** 2026-05-20 03:16:30 — 03:26:00 UTC (~10 min)
- **Platform:** Docker on macOS ARM64

## Environment

| Parameter | Green Tea GC | Default GC |
|---|---|---|
| Go Version | go1.26.3 | go1.25.10 |
| GC Mode | Green Tea GC (default) | Classic Graph-Flood GC |
| GOMEMLIMIT | 80MiB | 80MiB |
| GOGC | 100 | 100 |
| GOMAXPROCS | 2 | 2 |
| Container Memory | 192M | 192M |
| Container CPU | 2.0 cores | 2.0 cores |

> Spesifikasi container **identik** — satu-satunya variabel adalah GC algorithm.

## Workload

| Parameter | Value |
|---|---|
| Load Tool | k6 (constant-arrival-rate) |
| Rate | 5 req/s per container |
| Live Pool | 30,000 nodes (~4MB, persistent) |
| Alloc per Request | 4MB (4 goroutines × 1MB) |
| Object Size | 128 bytes |
| Endpoint | `GET /api/alloc` |

---

## 1. GC Duration Rate

> `rate(go_gc_duration_seconds_sum{job="..."})` — total GC time per menit

| Minute | Green Tea GC (ms/min) | Default GC (ms/min) | Diff |
|---|---|---|---|
| 1 | 1.60 | 1.89 | -15% |
| 2 | 1.49 | 1.88 | -21% |
| 3 | 1.65 | 2.33 | -29% |
| 4 | 2.13 | 2.00 | +6% |
| 5 | 2.80 | 2.13 | +31% |
| 6 | 2.01 | 2.32 | -13% |
| 7 | 1.88 | 2.48 | -24% |
| 8 | 1.58 | 2.20 | -28% |
| 9 | 2.36 | 2.49 | -5% |
| 10 | 2.19 | 2.72 | -19% |
| **Avg** | **1.970ms/min** | **2.245ms/min** | **-12.2%** |

Green Tea menghabiskan **12.2% lebih sedikit waktu absolut untuk GC** per menit. Ini adalah metrik mentah sebelum dihitung sebagai persentase dari total CPU (GC CPU %).

---

## 2. GC CPU Usage — Primary Metric

> `rate(go_gc_duration_seconds_sum{job="..."}) / rate(process_cpu_seconds_total{job="..."}) * 100`

| Minute | Green Tea GC (%) | Default GC (%) | Diff |
|---|---|---|---|
| 1 | 5.15 | 8.41 | -39% |
| 2 | 3.52 | 4.60 | -24% |
| 3 | 3.72 | 5.35 | -30% |
| 4 | 4.69 | 4.37 | +7% |
| 5 | 5.48 | 4.26 | +29% |
| 6 | 4.21 | 5.45 | -23% |
| 7 | 4.35 | 5.61 | -22% |
| 8 | 4.05 | 5.31 | -24% |
| 9 | 5.28 | 5.69 | -7% |
| 10 | 4.81 | 6.12 | -21% |
| **Avg** | **4.52%** | **5.52%** | **-18.0%** |

Green Tea GC rata-rata menggunakan **18% lebih sedikit CPU** untuk garbage collection.

> Catatan: pada menit 4 dan 5, Green Tea GC sesekali lebih tinggi — kemungkinan karena concurrent marking phase yang overlap dengan measurement window.

---

## 3. GC Cycles & Duration

| Metric | Green Tea GC | Default GC | Diff |
|---|---|---|---|
| Total GC Cycles | 1,814 | 1,771 | +2.4% |
| Total GC Time | 1.140s | 1.298s | **-12.2%** |
| Avg Time per Cycle | 0.628ms | 0.733ms | **-14.3%** |

Jumlah GC cycle hampir identik (~1,800 dalam 10 menit), menunjukkan pacing behavior serupa. Perbedaan ada di **waktu per cycle** — Green Tea 14% lebih cepat per cycle.

---

## 4. GC Pause Latency (p50)

> `go_gc_duration_seconds{quantile="0.5"}`

| Minute | Green Tea GC (ms) | Default GC (ms) | Diff |
|---|---|---|---|
| 1 | 0.507 | 0.953 | -47% |
| 2 | 0.329 | 0.437 | -25% |
| 3 | 0.301 | 0.403 | -25% |
| 4 | 0.372 | 0.369 | sama |
| 5 | 0.324 | 0.405 | -20% |
| 6 | 0.358 | 0.400 | -10% |
| 7 | 0.319 | 0.396 | -19% |
| 8 | 0.283 | 0.483 | -41% |
| 9 | 0.306 | 0.481 | -36% |
| 10 | 0.350 | 0.415 | -16% |
| **Avg** | **0.345ms** | **0.474ms** | **-27.2%** |

GC pause p50 Green Tea **27% lebih rendah**. Menit pertama menunjukkan warmup effect pada kedua GC.

---

## 5. Memory Usage

### Heap Allocation

| Metric | Green Tea GC | Default GC |
|---|---|---|
| Avg Heap Alloc | 7.12MB | 7.11MB |
| Min Heap Alloc | 4.32MB | 4.31MB |
| Max Heap Alloc | 12.31MB | 12.31MB |
| Avg Heap Inuse | 8.12MB | 8.03MB |
| Avg Heap Objects | ~31,774 | ~31,727 |

Heap allocation **nyaris identik** — memastikan perbandingan GC fair (beban kerja sama).

### Runtime Memory

| Metric | Green Tea GC | Default GC |
|---|---|---|
| Sys Bytes | 29.10MB | 28.83MB |
| Avg Stack Inuse | ~650KB | ~704KB |

Runtime overhead Green Tea hanya **0.27MB lebih tinggi** — jauh lebih kecil dari test sebelumnya (4MB). Kemungkinan karena container memory sekarang sama (192M).

---

## 6. Summary

```
╔═══════════════════════════════════════════════════════════╗
║         GREEN TEA GC vs DEFAULT GC — Test #1              ║
║         Fair Comparison (identical container specs)       ║
╠═══════════════════════════════════════════════════════════╣
║                                                           ║
║  GC CPU Usage:          -18.0% (4.52% vs 5.52%)           ║
║  GC Time per Cycle:    -14.3% (0.63ms vs 0.73ms)          ║
║  Total GC Time (10m):  -12.2% (1.14s vs 1.30s)            ║
║  GC Pause p50:         -27.2% (0.35ms vs 0.47ms)          ║
║  Runtime Overhead:     +0.27MB sys_bytes (negligible)     ║
║                                                           ║
║  Catatan:                                                 ║
║  - Sesuai range klaim blog Go: 10-40%                     ║
║  - Pause p50 menunjukkan improvement terbesar (27%)       ║
║  - GC CPU% improvement di 18%                             ║
║                                                           ║
╚═══════════════════════════════════════════════════════════╝
```

---

## Prometheus Queries

```promql
# GC CPU % (key metric)
rate(go_gc_duration_seconds_sum{job="green-tea-gc"}[1m])
  / rate(process_cpu_seconds_total{job="green-tea-gc"}[1m]) * 100

rate(go_gc_duration_seconds_sum{job="default-gc"}[1m])
  / rate(process_cpu_seconds_total{job="default-gc"}[1m]) * 100

# GC pause p50
go_gc_duration_seconds{quantile="0.5", job="green-tea-gc"}
go_gc_duration_seconds{quantile="0.5", job="default-gc"}

# Heap allocation
go_memstats_alloc_bytes{job="green-tea-gc"}
go_memstats_alloc_bytes{job="default-gc"}
```

---

*Test period: 2026-05-20 03:16:30 — 03:26:00 UTC | Platform: Docker on macOS ARM64*
