import http from 'k6/http';
import { check } from 'k6';
import { Rate, Trend } from 'k6/metrics';

const GTGC_URL = __ENV.GTGC_URL || 'http://localhost:8090';
const DEFAULT_GC_URL = __ENV.DEFAULT_GC_URL || 'http://localhost:8081';

const errorRate = new Rate('errors');
const gtgcResponseTime = new Trend('gtgc_response_ms');
const defaultResponseTime = new Trend('default_response_ms');
const gtgcHeapAlloc = new Trend('gtgc_heap_alloc_kb');
const defaultHeapAlloc = new Trend('default_heap_alloc_kb');
const gtgcGCCycles = new Trend('gtgc_gc_cycles');
const defaultGCCycles = new Trend('default_gc_cycles');

export const options = {
  scenarios: {
    gtgc: {
      executor: 'constant-arrival-rate',
      rate: 5,
      timeUnit: '1s',
      duration: '10m',
      exec: 'hitGTGC',
      preAllocatedVUs: 10,
    },
    gc_prev: {
      executor: 'constant-arrival-rate',
      rate: 5,
      timeUnit: '1s',
      duration: '10m',
      exec: 'hitDefault',
      preAllocatedVUs: 10,
    },
  },
  thresholds: {
    errors: ['rate<0.1'],
  },
};

export function setup() {
  const gtgcInfo = http.get(`${GTGC_URL}/api/info`);
  const defaultInfo = http.get(`${DEFAULT_GC_URL}/api/info`);

  console.log('=== Green Tea GC vs Default GC — Alloc Load Test ===');
  console.log(`Green Tea GC : ${GTGC_URL}`);
  console.log(`Default GC   : ${DEFAULT_GC_URL}`);

  if (gtgcInfo.status === 200) console.log(`Green Tea GC : ${gtgcInfo.body}`);
  if (defaultInfo.status === 200) console.log(`Default GC   : ${defaultInfo.body}`);

  console.log('');
  console.log('METRICS TO READ FROM PROMETHEUS:');
  console.log('  GC CPU %% = rate(go_gc_duration_seconds_sum{job="..."}) / rate(process_cpu_seconds_total{job="..."}) * 100');

  return {};
}

export function hitGTGC() {
  const res = http.get(`${GTGC_URL}/api/alloc`);
  errorRate.add(res.status !== 200);
  gtgcResponseTime.add(res.timings.duration);
  if (res.status === 200 && res.body) {
    try {
      const d = JSON.parse(res.body);
      gtgcHeapAlloc.add(d.heap_alloc / 1024);
      gtgcGCCycles.add(d.gc_cycles);
    } catch (e) {}
  }
}

export function hitDefault() {
  const res = http.get(`${DEFAULT_GC_URL}/api/alloc`);
  errorRate.add(res.status !== 200);
  defaultResponseTime.add(res.timings.duration);
  if (res.status === 200 && res.body) {
    try {
      const d = JSON.parse(res.body);
      defaultHeapAlloc.add(d.heap_alloc / 1024);
      defaultGCCycles.add(d.gc_cycles);
    } catch (e) {}
  }
}

export function handleSummary(data) {
  const gtgcDur = data.metrics.gtgc_response_ms;
  const defaultDur = data.metrics.default_response_ms;
  let comparison = '';

  if (gtgcDur && defaultDur) {
    const gAvg = gtgcDur.values.avg || 0;
    const gP95 = gtgcDur.values['p(95)'] || 0;
    const dAvg = defaultDur.values.avg || 0;
    const dP95 = defaultDur.values['p(95)'] || 0;

    comparison += `
  === RESPONSE TIME ===
                          Green Tea GC        Default GC
    Avg response:        ${gAvg.toFixed(2).padStart(10)} ms   ${dAvg.toFixed(2).padStart(10)} ms
    P95 response:        ${gP95.toFixed(2).padStart(10)} ms   ${dP95.toFixed(2).padStart(10)} ms
`;

    if (gAvg > 0 && dAvg > 0) {
      if (gAvg < dAvg) {
        comparison += `  >> Green Tea GC ${(100 - (gAvg / dAvg * 100)).toFixed(1)}% lebih cepat (avg)\n`;
      } else {
        comparison += `  >> Default GC ${(100 - (dAvg / gAvg * 100)).toFixed(1)}% lebih cepat (avg)\n`;
      }
    }
  }

  return {
    stdout: `
╔═══════════════════════════════════════════════════════╗
║     k6 Load Test — Green Tea GC vs Default GC        ║
╚═══════════════════════════════════════════════════════╝
  Total requests:  ${data.metrics.http_reqs.values.count}
  Errors:          ${data.metrics.errors.values.passes || 0}
  Duration:        ${(data.state.testRunDurationMs / 1000).toFixed(0)}s

${comparison}
  READ GC CPU %% FROM PROMETHEUS for real comparison.
`,
  };
}
