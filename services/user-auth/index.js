const config = require("./config");
const { pool } = require("./db");
const { migrate } = require("./db/migrate");
const { createApp } = require("./app");

async function main() {
  await migrate();

  const server = createApp().listen(config.port, () => {
    console.log(`user-auth running at http://localhost:${config.port}`);
  });

  const shutdown = () => {
    console.log("Shutting down...");
    server.close(() => pool.end().then(() => process.exit(0)));
  };
  process.on("SIGINT", shutdown);
  process.on("SIGTERM", shutdown);
}

main().catch((err) => {
  console.error("Failed to start user-auth:", err.message);
  process.exit(1);
});
