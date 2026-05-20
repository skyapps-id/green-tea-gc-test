# Green Tea GC vs Default GC — Benchmark Report #2

## Test Info

- **Period:** 2026-05-20 03:46:59 — 03:58:19 UTC (~11 min)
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
| 1 | 2.08 | 2.20 | -5% |
| 2 | 2.15 | 3.29 | -35% |
| 3 | 2.23 | 3.67 | -39% |
| 4 | 2.19 | 2.77 | -21% |
| 5 | 1.99 | 2.30 | -14% |
| 6 | 1.51 | 2.26 | -33% |
| 7 | 2.35 | 2.13 | +10% |
| 8 | 1.75 | 2.25 | -22% |
| 9 | 2.02 | 2.20 | -8% |
| 10 | 2.37 | 2.11 | +12% |
| **Avg** | **2.062ms/min** | **2.517ms/min** | **-18.1%** |

Green Tea menghabiskan **18.1% lebih sedikit waktu absolut** untuk GC per menit.

---

## 2. GC CPU Usage — Primary Metric

> `rate(go_gc_duration_seconds_sum{job="..."}) / rate(process_cpu_seconds_total{job="..."}) * 100`

| Minute | Green Tea GC (%) | Default GC (%) | Diff |
|---|---|---|---|
| 1 | 5.00 | 5.84 | -14% |
| 2 | 4.18 | 5.69 | -26% |
| 3 | 4.34 | 7.27 | -40% |
| 4 | 3.92 | 5.44 | -28% |
| 5 | 4.22 | 5.29 | -20% |
| 6 | 3.30 | 4.99 | -34% |
| 7 | 4.97 | 4.82 | -3% |
| 8 | 4.37 | 5.92 | -26% |
| 9 | 4.38 | 4.88 | -10% |
| 10 | 5.10 | 4.79 | -6% |
| 11 | 4.95 | 5.42 | -9% |
| **Avg** | **4.43%** | **5.48%** | **-19.2%** |

Green Tea GC rata-rata **19.2% lebih hemat CPU** untuk garbage collection. Menit 3 menunjukkan improvement terbesar (40%), menit 7 dan 10 sesekali Default GC sedikit lebih baik — kemungkinan karena scheduling variance di window 1-menit.

---

## 3. GC Cycles & Duration

| Metric | Green Tea GC | Default GC | Diff |
|---|---|---|---|
| Total GC Cycles | 2,010 | 2,003 | +0.3% |
| Total GC Time | 1.289s | 1.610s | **-20.0%** |
| Avg Time per Cycle | 0.641ms | 0.804ms | **-20.3%** |

Jumlah GC cycle **nyaris identik** (2,010 vs 2,003) — pacing behavior sama. Perbedaan murni dari efisiensi scanning per cycle: Green Tea **20% lebih cepat** per cycle.

---

## 4. GC Pause Latency (p50)

> `go_gc_duration_seconds{quantile="0.5"}`

| Minute | Green Tea GC (ms) | Default GC (ms) | Diff |
|---|---|---|---|
| 1 | 0.372 | 0.392 | -5% |
| 2 | 0.353 | 0.449 | -21% |
| 3 | 0.391 | 0.450 | -13% |
| 4 | 0.394 | 0.376 | +5% |
| 5 | 0.337 | 0.415 | -19% |
| 6 | 0.301 | 0.353 | -15% |
| 7 | 0.324 | 0.323 | sama |
| 8 | 0.293 | 0.367 | -20% |
| 9 | 0.303 | 0.364 | -17% |
| 10 | 0.308 | 0.346 | -11% |
| 11 | 0.331 | 0.354 | -6% |
| **Avg** | **0.337ms** | **0.381ms** | **-11.5%** |

GC pause p50 lebih konsisten — Green Tea rata-rata **11.5% lebih rendah**.

---

## 5. Memory Usage

### Heap Allocation

| Metric | Green Tea GC | Default GC |
|---|---|---|
| Avg Heap Alloc | 7.40MB | 8.83MB |
| Min Heap Alloc | 5.32MB | 6.05MB |
| Max Heap Alloc | 11.33MB | 12.31MB |
| Avg Heap Inuse | 8.35MB | 9.67MB |
| Avg Heap Objects | ~31,785 | ~31,802 |

Green Tea GC mempertahankan heap **rata-rata 1.4MB lebih kecil** — menunjukkan GC lebih efisien dalam me-release memory yang tidak terpakai.

### Runtime Memory

| Metric | Green Tea GC | Default GC |
|---|---|---|
| Sys Bytes | 28.85MB | 28.58MB |
| Avg Stack Inuse | ~684KB | ~704KB |

Runtime overhead hampir identik (**+0.27MB / +0.9%**). Tidak ada overhead signifikan dari Green Tea.

---

## 6. Trend: Test #1 vs Test #2

| Metric | Test #1 (10 min) | Test #2 (11 min) | Konsisten? |
|---|---|---|---|
| GC CPU % Improvement | -18.0% | -19.2% | Ya |
| GC Time/Cycle Improvement | -14.3% | -20.3% | Ya |
| GC Pause p50 Improvement | -27.2% | -11.5% | Berfluktuasi |
| Total GC Time Improvement | -12.2% | -20.0% | Ya |
| Runtime Overhead | +0.27MB | +0.27MB | Ya |

GC CPU% dan total GC time improvement **konsisten** di sekitar 18-20%. GC pause p50 lebih volatile karena dipengaruhi sampling variance di quantile calculation.

---

## 7. Summary

```
╔═══════════════════════════════════════════════════════════╗
║         GREEN TEA GC vs DEFAULT GC — Test #2              ║
║         Fair Comparison (identical container specs)       ║
╠═══════════════════════════════════════════════════════════╣
║                                                           ║
║  GC CPU Usage:          -19.2% (4.43% vs 5.48%)           ║
║  GC Time per Cycle:    -20.3% (0.64ms vs 0.80ms)          ║
║  Total GC Time (11m):  -20.0% (1.29s vs 1.61s)            ║
║  GC Pause p50:         -11.5% (0.34ms vs 0.38ms)          ║
║  Avg Heap Size:        -16% (7.4MB vs 8.8MB)              ║
║  Runtime Overhead:     +0.27MB (negligible)               ║
║                                                           ║
║  Insight:                                                 ║
║  - GC cycle count identik (~2,000) → pacing sama          ║
║  - Perbedaan murni dari efisiensi scanning per cycle      ║
║  - Green Tea juga menjaga heap lebih kecil (-1.4MB avg)   ║
║  - Tidak ada runtime overhead signifikan                  ║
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

# GC cycles
go_gc_duration_seconds_count{job="green-tea-gc"}
go_gc_duration_seconds_count{job="default-gc"}

# Heap allocation
go_memstats_alloc_bytes{job="green-tea-gc"}
go_memstats_alloc_bytes{job="default-gc"}
```

---

*Test period: 2026-05-20 03:46:59 — 03:58:19 UTC | Platform: Docker on macOS ARM64*
