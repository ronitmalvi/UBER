const bcrypt = require("bcryptjs");
const config = require("../config");
const HttpError = require("../utils/httpError");
const { withTransaction } = require("../db");
const users = require("../repository/userRepository");
const refreshTokens = require("../repository/refreshTokenRepository");
const { signAccessToken, newRefreshToken, hashToken } = require("../utils/tokens");
const { recordAuth } = require("../utils/metrics");

// Used when the email is unknown so login takes the same time either way
// (prevents finding out which emails are registered).
const DUMMY_HASH = bcrypt.hashSync("dummy-password-for-timing", config.bcryptRounds);

function refreshExpiry() {
  return new Date(Date.now() + config.jwt.refreshTokenTtlDays * 24 * 60 * 60 * 1000);
}

async function issueTokens(user, client) {
  const access = signAccessToken(user);
  const refresh = newRefreshToken();
  await refreshTokens.save(user.id, refresh.hash, refreshExpiry(), client);

  return {
    token_type: "Bearer",
    access_token: access.token,
    expires_in: access.expiresIn,
    refresh_token: refresh.token,
  };
}

// POST /api/v1/auth/register
async function register(req, res) {
  const { name, email, phone, password, role } = req.body;
  const passwordHash = await bcrypt.hash(password, config.bcryptRounds);

  let user;
  try {
    user = await users.createUser({ name, email, phone, passwordHash, role });
  } catch (err) {
    recordAuth("register", false);
    throw err;
  }
  const tokens = await issueTokens(user);
  recordAuth("register", true);

  res.status(201).json({ success: true, user, ...tokens });
}

// POST /api/v1/auth/login
async function login(req, res) {
  const { email, password } = req.body;

  const found = await users.findByEmailWithPassword(email);
  const ok = await bcrypt.compare(password, found ? found.passwordHash : DUMMY_HASH);

  if (!found || !ok) {
    recordAuth("login", false);
    throw new HttpError(401, "Invalid email or password");
  }

  const { passwordHash, ...user } = found;
  const tokens = await issueTokens(user);
  recordAuth("login", true);

  res.json({ success: true, user, ...tokens });
}

// POST /api/v1/auth/refresh  — rotates the refresh token
async function refresh(req, res) {
  const tokenHash = hashToken(req.body.refresh_token);

  const result = await withTransaction(async (client) => {
    const stored = await refreshTokens.findForUpdate(client, tokenHash);

    if (!stored) {
      return { error: "Invalid refresh token" };
    }

    if (stored.revoked_at) {
      // A revoked token was presented again: it may have been stolen.
      // Log the user out everywhere.
      await refreshTokens.revokeAllForUser(client, stored.user_id);
      return { error: "Refresh token was already used; please log in again" };
    }

    if (new Date(stored.expires_at) <= new Date()) {
      return { error: "Refresh token expired" };
    }

    const user = await users.findById(stored.user_id);
    if (!user) {
      return { error: "User no longer exists" };
    }

    await refreshTokens.revoke(client, stored.id);
    return { user, tokens: await issueTokens(user, client) };
  });

  if (result.error) {
    recordAuth("refresh", false);
    throw new HttpError(401, result.error);
  }
  recordAuth("refresh", true);

  res.json({ success: true, user: result.user, ...result.tokens });
}

// POST /api/v1/auth/logout
async function logout(req, res) {
  await refreshTokens.revokeByHash(hashToken(req.body.refresh_token));
  recordAuth("logout", true);
  res.status(204).end();
}

// GET /api/v1/auth/me
async function me(req, res) {
  const user = await users.findById(req.user.id);
  if (!user) {
    throw new HttpError(404, "User not found");
  }
  res.json({ success: true, user });
}

module.exports = { register, login, refresh, logout, me };
