const express = require("express");
const authRoutes = require("./routes/authRoutes");
const notFound = require("./middleware/notFound");
const errorHandler = require("./middleware/errorhandler");
const config = require("./config");
const { httpMetrics, markBase, metricsHandler } = require("./utils/metrics");

function createApp() {
  const app = express();

  app.disable("x-powered-by");
  app.use(httpMetrics);
  app.use(express.json({ limit: "100kb" }));

  app.get("/metrics", metricsHandler(config.metricsToken));
  app.get("/health", (req, res) => res.json({ status: "UP", app: "user-auth" }));
  app.use("/api/v1/auth", markBase, authRoutes);

  app.use(notFound);
  app.use(errorHandler);

  return app;
}

module.exports = { createApp };
