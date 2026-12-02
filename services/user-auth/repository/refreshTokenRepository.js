const { query } = require("../db");

async function save(userId, tokenHash, expiresAt, client = { query }) {
  await client.query(
    `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
    [userId, tokenHash, expiresAt],
  );
}

// Locks the row so two concurrent refreshes cannot both use it.
async function findForUpdate(client, tokenHash) {
  const { rows } = await client.query(
    `SELECT id, user_id, expires_at, revoked_at FROM refresh_tokens WHERE token_hash = $1 FOR UPDATE`,
    [tokenHash],
  );
  return rows[0] || null;
}

async function revoke(client, id) {
  await client.query(`UPDATE refresh_tokens SET revoked_at = now() WHERE id = $1`, [id]);
}

async function revokeByHash(tokenHash) {
  await query(
    `UPDATE refresh_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL`,
    [tokenHash],
  );
}

async function revokeAllForUser(client, userId) {
  await client.query(
    `UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`,
    [userId],
  );
}

module.exports = { save, findForUpdate, revoke, revokeByHash, revokeAllForUser };
