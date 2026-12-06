const crypto = require("crypto");
const client = require("prom-client");

// One registry for this service; Prometheus scrapes it from GET /metrics.
const registry = new client.Registry();
registry.setDefaultLabels({ service: "user-auth" });
client.collectDefaultMetrics({ register: registry }); // CPU, memory, event loop lag

const httpRequests = new client.Counter({
  name: "http_requests_total",
  help: "HTTP requests by method, route template and status code.",
  labelNames: ["method", "route", "status"],
  registers: [registry],
});

const httpDuration = new client.Histogram({
  name: "http_request_duration_seconds",
  help: "HTTP request latency by method and route template.",
  labelNames: ["method", "route"],
  // bcrypt makes login/register take ~50-300 ms, so the buckets reach higher.
  buckets: [0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5],
  registers: [registry],
});

const authEvents = new client.Counter({
  name: "auth_events_total",
  help: "Auth outcomes: register/login/refresh/logout with success or failure.",
  labelNames: ["action", "result"],
  registers: [registry],
});

// Route template ("/api/v1/auth/login"), never the raw URL, to keep series bounded.
// Express resets req.baseUrl once the request leaves a router, so routers are
// mounted behind markBase, which saves the prefix while it is still known.
function routeOf(req, res) {
  if (req.route && req.route.path) {
    return `${res.locals.routeBase || ""}${req.route.path}`;
  }
  return "unmatched";
}

function markBase(req, res, next) {
  res.locals.routeBase = req.baseUrl;
  next();
}

function httpMetrics(req, res, next) {
  const end = httpDuration.startTimer();
  res.on("finish", () => {
    const route = routeOf(req, res);
    if (route === "/metrics") return;
    httpRequests.inc({ method: req.method, route, status: String(res.statusCode) });
    end({ method: req.method, route });
  });
  next();
}

function recordAuth(action, success) {
  authEvents.inc({ action, result: success ? "success" : "failure" });
}

// GET /metrics. With METRICS_TOKEN set, requires "Authorization: Bearer <token>".
function metricsHandler(token) {
  return async (req, res) => {
    if (token) {
      const [scheme, got = ""] = (req.headers.authorization || "").split(" ");
      const a = Buffer.from(got);
      const b = Buffer.from(token);
      if (scheme !== "Bearer" || a.length !== b.length || !crypto.timingSafeEqual(a, b)) {
        return res.status(401).send("unauthorized");
      }
    }
    res.set("Content-Type", registry.contentType);
    res.send(await registry.metrics());
  };
}

module.exports = { registry, httpMetrics, markBase, recordAuth, metricsHandler };
