# Green Tea GC vs Default GC — Benchmark Report #3

## Test Info

- **Period:** 2026-05-20 04:19:15 — 04:30:16 UTC (~11 min)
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
| 1 | 0.47 | 0.09 | warmup |
| 2 | 1.48 | 2.62 | -44% |
| 3 | 1.73 | 2.21 | -22% |
| 4 | 1.30 | 1.74 | -25% |
| 5 | 1.34 | 1.49 | -10% |
| 6 | 1.35 | 1.62 | -17% |
| 7 | 1.77 | 1.40 | +27% |
| 8 | 1.60 | 1.84 | -13% |
| 9 | 1.49 | 1.95 | -24% |
| 10 | 1.44 | 1.48 | -3% |
| 11 | 1.06 | 1.65 | -36% |
| **Avg** | **1.457ms/min** | **1.800ms/min** | **-19.0%** |

Green Tea menghabiskan **19.0% lebih sedikit waktu absolut** untuk GC per menit.

---

## 2. GC CPU Usage — Primary Metric

> `rate(go_gc_duration_seconds_sum{job="..."}) / rate(process_cpu_seconds_total{job="..."}) * 100`

| Minute | Green Tea GC (%) | Default GC (%) | Diff |
|---|---|---|---|
| 1 | 5.84 | 4.93 | +19% |
| 2 | 3.22 | 6.05 | -47% |
| 3 | 4.16 | 5.60 | -26% |
| 4 | 3.58 | 5.14 | -30% |
| 5 | 3.86 | 4.43 | -13% |
| 6 | 3.85 | 4.71 | -18% |
| 7 | 4.80 | 4.03 | +19% |
| 8 | 4.32 | 4.99 | -13% |
| 9 | 4.20 | 5.32 | -21% |
| 10 | 3.84 | 4.13 | -7% |
| 11 | 3.83 | 4.50 | -15% |
| **Avg** | **3.97%** | **4.89%** | **-18.9%** |

Green Tea GC rata-rata **18.9% lebih hemat CPU** untuk garbage collection. Menit 2 menunjukkan improvement terbesar (47%), menit 1 dan 7 sesekali Default GC lebih baik — warmup effect dan scheduling variance.

---

## 3. GC Cycles & Duration

| Metric | Green Tea GC | Default GC | Diff |
|---|---|---|---|
| Total GC Cycles | 2,047 | 1,975 | +3.6% |
| Total GC Time | 0.887s | 1.057s | **-16.0%** |
| Avg Time per Cycle | 0.434ms | 0.535ms | **-19.0%** |

Green Tea sedikit lebih sering trigger GC (+3.6%), tapi waktu per cycle **19% lebih cepat**. Net total GC time tetap 16% lebih rendah.

---

## 4. GC Pause Latency (p50)

> `go_gc_duration_seconds{quantile="0.5"}`

| Minute | Green Tea GC (ms) | Default GC (ms) | Diff |
|---|---|---|---|
| 1 | 0.299 | 1.113 | -73% |
| 2 | 0.284 | 0.289 | -2% |
| 3 | 0.291 | 0.323 | -10% |
| 4 | 0.270 | 0.299 | -10% |
| 5 | 0.282 | 0.274 | +3% |
| 6 | 0.262 | 0.286 | -8% |
| 7 | 0.278 | 0.283 | -2% |
| 8 | 0.293 | 0.306 | -4% |
| 9 | 0.283 | 0.308 | -8% |
| 10 | 0.249 | 0.290 | -14% |
| 11 | 0.265 | 0.306 | -13% |
| **Avg** | **0.276ms** | **0.296ms** | **-7.0%** |

GC pause p50 **7% lebih rendah** — improvement lebih kecil dibanding Test #1 dan #2. Namun menit 1 menunjukkan warmup effect signifikan pada Default GC (1.1ms).

---

## 5. Memory Usage

### Heap Allocation

| Metric | Green Tea GC | Default GC |
|---|---|---|
| Avg Heap Alloc | 7.12MB | 7.31MB |
| Min Heap Alloc | 4.32MB | 4.31MB |
| Max Heap Alloc | 11.33MB | 9.31MB |
| Avg Heap Inuse | 8.02MB | 8.15MB |
| Avg Heap Objects | ~31,763 | ~31,739 |

Heap allocation **nyaris identik**. Green Tea sedikit lebih sering mencapai peak heap lebih tinggi (11.33MB vs 9.31MB).

### Runtime Memory

| Metric | Green Tea GC | Default GC |
|---|---|---|
| Sys Bytes | 28.92MB | 28.58MB |
| Avg Stack Inuse | ~691KB | ~698KB |

Runtime overhead **+0.34MB** (+1.2%) — masih negligible.

---

## 6. Trend: Test #1 vs #2 vs #3

| Metric | Test #1 (10 min) | Test #2 (11 min) | Test #3 (11 min) | **Konsisten** |
|---|---|---|---|---|
| GC CPU % | -18.0% | -19.2% | -18.9% | **Ya (~19%)** |
| GC Time/Cycle | -14.3% | -20.3% | -19.0% | **Ya (~18%)** |
| Total GC Time | -12.2% | -20.0% | -16.0% | **Ya (~16%)** |
| GC Pause p50 | -27.2% | -11.5% | -7.0% | Menurun |
| Runtime Overhead | +0.27MB | +0.27MB | +0.34MB | negligible |

GC CPU% improvement sangat konsisten di **18-19%** di semua 3 test. GC pause p50 menunjukkan tren menurun — kemungkinan karena Default GC semakin "warm" dan efisien di test berturut-turut, atau variance sampling.

---

## 7. Summary

```
╔═══════════════════════════════════════════════════════════╗
║         GREEN TEA GC vs DEFAULT GC — Test #3              ║
║         Fair Comparison (identical container specs)       ║
╠═══════════════════════════════════════════════════════════╣
║                                                           ║
║  GC CPU Usage:          -18.9% (3.97% vs 4.89%)           ║
║  GC Time per Cycle:    -19.0% (0.43ms vs 0.54ms)          ║
║  Total GC Time (11m):  -16.0% (0.89s vs 1.06s)            ║
║  GC Pause p50:         -7.0% (0.28ms vs 0.30ms)           ║
║  Runtime Overhead:     +0.34MB (negligible)               ║
║                                                           ║
║  Insight:                                                 ║
║  - 3 test berturut-turut mengkonfirmasi range 18-20%      ║
║  - Sesuai klaim blog Go (10-40%), berada di median        ║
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

*Test period: 2026-05-20 04:19:15 — 04:30:16 UTC | Platform: Docker on macOS ARM64*
