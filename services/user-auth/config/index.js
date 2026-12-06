require("dotenv").config({ quiet: true });

function required(name) {
  const value = process.env[name];
  if (!value) {
    throw new Error(`Missing required environment variable ${name}`);
  }
  return value;
}

const jwtSecret = required("JWT_SECRET");
if (jwtSecret.length < 32) {
  console.warn("[config] JWT_SECRET is shorter than 32 characters; use a long random value outside local dev");
}

module.exports = {
  port: Number(process.env.PORT || 4000),

  jwt: {
    secret: jwtSecret,
    issuer: process.env.JWT_ISSUER || "uber-auth",
    audience: process.env.JWT_AUDIENCE || "uber-api",
    accessTokenTtl: process.env.ACCESS_TOKEN_TTL || "15m",
    refreshTokenTtlDays: Number(process.env.REFRESH_TOKEN_TTL_DAYS || 30),
  },

  db: {
    host: process.env.DB_HOST || "localhost",
    port: Number(process.env.DB_PORT || 5432),
    user: process.env.DB_USER,
    password: process.env.DB_PASSWORD,
    database: process.env.DB_NAME,
    // Same values as the ride service: "disable" for local, "require" for Supabase.
    ssl: (process.env.DB_SSLMODE || "disable") !== "disable",
  },

  bcryptRounds: Number(process.env.BCRYPT_ROUNDS || 10),

  // When set, GET /metrics requires "Authorization: Bearer <token>".
  metricsToken: process.env.METRICS_TOKEN || "",
};
