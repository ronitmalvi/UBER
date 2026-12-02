const HttpError = require("../utils/httpError");
const { verifyAccessToken } = require("../utils/tokens");

// Requires "Authorization: Bearer <access token>" and sets req.user = { id, role }.
const authenticate = (req, res, next) => {
  const [scheme, token] = (req.headers.authorization || "").split(" ");

  if (scheme !== "Bearer" || !token) {
    throw new HttpError(401, "Missing bearer token");
  }

  try {
    const claims = verifyAccessToken(token);
    req.user = { id: Number(claims.sub), role: claims.role };
  } catch (err) {
    throw new HttpError(401, err.name === "TokenExpiredError" ? "Token expired" : "Invalid token");
  }

  next();
};

module.exports = authenticate;
