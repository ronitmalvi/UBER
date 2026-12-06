// Integration tests: need a reachable Postgres configured through .env or env vars.
// Each run uses unique emails/phones, so it is safe against a shared dev database.
const { test, before, after } = require("node:test");
const assert = require("node:assert/strict");
const request = require("supertest");
const jwt = require("jsonwebtoken");

const config = require("../config");
const { pool } = require("../db");
const { migrate } = require("../db/migrate");
const { createApp } = require("../app");

const app = createApp();
const run = `${Date.now()}${Math.floor(Math.random() * 1000)}`;

function newUser(overrides = {}) {
  const n = Math.floor(Math.random() * 1e9);
  return {
    name: "Test Rider",
    email: `rider.${run}.${n}@example.com`,
    phone: `9${String(n).padStart(9, "0")}`,
    password: "s3cret-password",
    role: "rider",
    ...overrides,
  };
}

before(async () => {
  await migrate();
});

after(async () => {
  await pool.query(`DELETE FROM app_users WHERE email LIKE $1`, [`%.${run}.%@example.com`]);
  await pool.end();
});

test("health", async () => {
  const res = await request(app).get("/health");
  assert.equal(res.status, 200);
  assert.equal(res.body.status, "UP");
});

test("register returns user and tokens with the expected claims", async () => {
  const body = newUser();
  const res = await request(app).post("/api/v1/auth/register").send(body);

  assert.equal(res.status, 201);
  assert.equal(res.body.user.email, body.email);
  assert.equal(res.body.user.role, "RIDER");
  assert.equal(res.body.user.password_hash, undefined);
  assert.ok(res.body.refresh_token);

  const claims = jwt.verify(res.body.access_token, config.jwt.secret, {
    algorithms: ["HS256"],
    issuer: config.jwt.issuer,
    audience: config.jwt.audience,
  });
  assert.equal(claims.sub, String(res.body.user.id));
  assert.equal(claims.role, "RIDER");
  assert.ok(res.body.expires_in > 0);
});

test("register validates input", async () => {
  const res = await request(app)
    .post("/api/v1/auth/register")
    .send(newUser({ email: "not-an-email", password: "short", role: "ADMIN" }));

  assert.equal(res.status, 400);
  const fields = res.body.details.map((d) => d.field).sort();
  assert.deepEqual(fields, ["email", "password", "role"]);
});

test("duplicate email or phone is rejected with 409", async () => {
  const body = newUser();
  assert.equal((await request(app).post("/api/v1/auth/register").send(body)).status, 201);

  const sameEmail = await request(app)
    .post("/api/v1/auth/register")
    .send(newUser({ email: body.email }));
  assert.equal(sameEmail.status, 409);
  assert.match(sameEmail.body.error, /email/);

  const samePhone = await request(app)
    .post("/api/v1/auth/register")
    .send(newUser({ phone: body.phone }));
  assert.equal(samePhone.status, 409);
  assert.match(samePhone.body.error, /phone/);
});

test("login: correct password works, wrong password and unknown email give 401", async () => {
  const body = newUser({ role: "DRIVER" });
  await request(app).post("/api/v1/auth/register").send(body);

  const ok = await request(app)
    .post("/api/v1/auth/login")
    .send({ email: body.email.toUpperCase(), password: body.password });
  assert.equal(ok.status, 200);
  assert.equal(ok.body.user.role, "DRIVER");

  const wrong = await request(app)
    .post("/api/v1/auth/login")
    .send({ email: body.email, password: "wrong-password" });
  assert.equal(wrong.status, 401);

  const unknown = await request(app)
    .post("/api/v1/auth/login")
    .send({ email: `nobody.${run}@example.com`, password: "whatever123" });
  assert.equal(unknown.status, 401);
  assert.equal(unknown.body.error, wrong.body.error);
});

test("me requires a valid token", async () => {
  const reg = await request(app).post("/api/v1/auth/register").send(newUser());

  const ok = await request(app)
    .get("/api/v1/auth/me")
    .set("Authorization", `Bearer ${reg.body.access_token}`);
  assert.equal(ok.status, 200);
  assert.equal(ok.body.user.id, reg.body.user.id);

  assert.equal((await request(app).get("/api/v1/auth/me")).status, 401);

  const forged = jwt.sign({ role: "RIDER" }, "some-other-secret", {
    subject: String(reg.body.user.id),
    issuer: config.jwt.issuer,
    audience: config.jwt.audience,
  });
  const bad = await request(app).get("/api/v1/auth/me").set("Authorization", `Bearer ${forged}`);
  assert.equal(bad.status, 401);
});

test("refresh rotates tokens and detects reuse", async () => {
  const reg = await request(app).post("/api/v1/auth/register").send(newUser());
  const first = reg.body.refresh_token;

  const r1 = await request(app).post("/api/v1/auth/refresh").send({ refresh_token: first });
  assert.equal(r1.status, 200);
  assert.notEqual(r1.body.refresh_token, first);
  assert.ok(r1.body.access_token);

  // Reusing the old token fails and revokes the whole session family.
  const reuse = await request(app).post("/api/v1/auth/refresh").send({ refresh_token: first });
  assert.equal(reuse.status, 401);

  const second = await request(app)
    .post("/api/v1/auth/refresh")
    .send({ refresh_token: r1.body.refresh_token });
  assert.equal(second.status, 401);
});

test("logout revokes the refresh token", async () => {
  const reg = await request(app).post("/api/v1/auth/register").send(newUser());

  const out = await request(app)
    .post("/api/v1/auth/logout")
    .send({ refresh_token: reg.body.refresh_token });
  assert.equal(out.status, 204);

  const after = await request(app)
    .post("/api/v1/auth/refresh")
    .send({ refresh_token: reg.body.refresh_token });
  assert.equal(after.status, 401);
});

test("unknown route and malformed JSON", async () => {
  assert.equal((await request(app).get("/nope")).status, 404);

  const res = await request(app)
    .post("/api/v1/auth/login")
    .set("Content-Type", "application/json")
    .send("{bad json");
  assert.equal(res.status, 400);
});

test("metrics expose request counts and auth outcomes", async () => {
  const body = newUser();
  await request(app).post("/api/v1/auth/register").send(body);
  await request(app).post("/api/v1/auth/login").send({ email: body.email, password: "wrong-password" });
  await request(app).get(`/api/v1/auth/does-not-exist-${run}`);

  const res = await request(app).get("/metrics");
  assert.equal(res.status, 200);

  const text = res.text;
  assert.match(text, /auth_events_total\{action="register",result="success",service="user-auth"\} \d+/);
  assert.match(text, /auth_events_total\{action="login",result="failure",service="user-auth"\} \d+/);
  assert.match(text, /http_requests_total\{method="POST",route="\/api\/v1\/auth\/login",status="401",service="user-auth"\} \d+/);
  assert.match(text, /http_requests_total\{method="GET",route="unmatched",status="404",service="user-auth"\} \d+/);
  assert.match(text, /process_cpu_seconds_total/);
  // raw URLs must never become labels
  assert.doesNotMatch(text, new RegExp(`does-not-exist-${run}`));
});
