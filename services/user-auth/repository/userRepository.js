const { query } = require("../db");

const USER_COLUMNS = "id, name, email, phone, role, created_at";

function toUser(row) {
  if (!row) return null;
  return {
    id: Number(row.id),
    name: row.name,
    email: row.email,
    phone: row.phone,
    role: row.role,
    created_at: row.created_at,
  };
}

async function createUser({ name, email, phone, passwordHash, role }) {
  const { rows } = await query(
    `INSERT INTO app_users (name, email, phone, password_hash, role)
     VALUES ($1, $2, $3, $4, $5)
     RETURNING ${USER_COLUMNS}`,
    [name, email, phone, passwordHash, role],
  );
  return toUser(rows[0]);
}

// Returns the user plus password_hash, for login only.
async function findByEmailWithPassword(email) {
  const { rows } = await query(
    `SELECT ${USER_COLUMNS}, password_hash FROM app_users WHERE email = $1`,
    [email],
  );
  if (!rows[0]) return null;
  return { ...toUser(rows[0]), passwordHash: rows[0].password_hash };
}

async function findById(id) {
  const { rows } = await query(`SELECT ${USER_COLUMNS} FROM app_users WHERE id = $1`, [id]);
  return toUser(rows[0]);
}

module.exports = { createUser, findByEmailWithPassword, findById, toUser };
