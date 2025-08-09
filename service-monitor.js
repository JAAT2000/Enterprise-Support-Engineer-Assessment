const fs = require("fs");
const path = require("path");

// ---- Config ----
const BASE_URL = process.env.MONITOR_BASE_URL || "http://localhost:8080";
const API_KEY  = process.env.MONITOR_API_KEY  || "key_DEF456";
const TIMEOUT_MS = Number(process.env.MONITOR_TIMEOUT_MS || 3000); // per-request timeout
const LATENCY_BUDGET_MS = Number(process.env.MONITOR_LATENCY_BUDGET_MS || 500);

// Endpoints to check
const ENDPOINTS = [
  { name: "export", url: "/api/export", headers: { "X-API-Key": API_KEY } },
  { name: "audit",  url: "/api/audit",  headers: { "X-API-Key": API_KEY } },
  { name: "health", url: "/health",     headers: {} },
];

// ---- Helpers ----
function nowIso() {
  return new Date().toISOString();
}

async function checkEndpoint(baseUrl, ep) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), TIMEOUT_MS);

  const start = process.hrtime.bigint();
  let status = 0;
  let error = null;

  try {
    const res = await fetch(baseUrl + ep.url, {
      method: "GET",
      headers: { ...ep.headers },
      signal: controller.signal,
    });
    status = res.status;
  } catch (e) {
    error = e.name === "AbortError" ? `timeout>${TIMEOUT_MS}ms` : (e && e.message) || String(e);
  } finally {
    clearTimeout(timer);
  }

  const end = process.hrtime.bigint();
  const latencyMs = Number(end - start) / 1e6;

  // Validation rules
  const statusOk  = status === 200;
  const latencyOk = latencyMs < LATENCY_BUDGET_MS;
  const ok = !error && statusOk && latencyOk;

  return {
    name: ep.name,
    url: baseUrl + ep.url,
    status,
    latency_ms: Math.round(latencyMs),
    passed: ok,
    checks: {
      status_200: statusOk,
      latency_lt_500ms: latencyOk,
      no_error: !error,
    },
    error: error || null,
    timestamp: nowIso(),
  };
}

async function main() {
  const startedAt = nowIso();

  const results = [];
  for (const ep of ENDPOINTS) {
    const r = await checkEndpoint(BASE_URL, ep);
    results.push(r);
  }

  const allHealthy = results.every(r => r.passed);

  // Prepare report
  const report = {
    started_at: startedAt,
    finished_at: nowIso(),
    base_url: BASE_URL,
    latency_budget_ms: LATENCY_BUDGET_MS,
    timeout_ms: TIMEOUT_MS,
    results,
    summary: {
      total: results.length,
      passed: results.filter(r => r.passed).length,
      failed: results.filter(r => !r.passed).length,
      all_healthy: allHealthy,
    },
  };

  // We write report into /monitoring
  const reportsDir = path.join(process.cwd(), "monitoring");
  const ts = new Date().toISOString().replace(/[:.]/g, "-");
  const filePath = path.join(reportsDir, `monitoring-report-${ts}.json`);
  fs.writeFileSync(filePath, JSON.stringify(report, null, 2), "utf-8");

  // Console summary
  console.log(`[monitor] Base: ${BASE_URL}`);
  for (const r of results) {
    console.log(
      `[monitor] ${r.name.padEnd(6)} | status=${r.status} | latency=${r.latency_ms}ms | ok=${r.passed}` +
      (r.error ? ` | error=${r.error}` : "")
    );
  }
  console.log(`[monitor] Report: ${filePath}`);
  process.exit(allHealthy ? 0 : 1);
}

main().catch(err => {
  console.error("[monitor] fatal:", err);
  process.exit(1);
});