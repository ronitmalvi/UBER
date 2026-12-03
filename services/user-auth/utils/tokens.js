const crypto = require("crypto");
const jwt = require("jsonwebtoken");
const config = require("../config");

// Access token read by every other service. Claims:
//   sub  = user id (string), role = RIDER | DRIVER, name
function signAccessToken(user) {
  const token = jwt.sign(
    { role: user.role, name: user.name },
    config.jwt.secret,
    {
      algorithm: "HS256",
      subject: String(user.id),
      issuer: config.jwt.issuer,
      audience: config.jwt.audience,
      expiresIn: config.jwt.accessTokenTtl,
    },
  );

  const { exp, iat } = jwt.decode(token);
  return { token, expiresIn: exp - iat };
}

function verifyAccessToken(token) {
  return jwt.verify(token, config.jwt.secret, {
    algorithms: ["HS256"],
    issuer: config.jwt.issuer,
    audience: config.jwt.audience,
  });
}

// Refresh tokens are random strings; only their SHA-256 hash is stored.
function newRefreshToken() {
  const token = crypto.randomBytes(48).toString("base64url");
  return { token, hash: hashToken(token) };
}

function hashToken(token) {
  return crypto.createHash("sha256").update(token).digest("hex");
}

module.exports = { signAccessToken, verifyAccessToken, newRefreshToken, hashToken };
