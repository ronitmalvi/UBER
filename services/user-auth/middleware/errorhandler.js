const HttpError = require("../utils/httpError");

// eslint-disable-next-line no-unused-vars
const errorHandlerMiddleware = (err, req, res, next) => {
  if (err instanceof HttpError) {
    return res.status(err.status).json({
      success: false,
      error: err.message,
      ...(err.details ? { details: err.details } : {}),
    });
  }

  // Malformed JSON body
  if (err.type === "entity.parse.failed") {
    return res.status(400).json({ success: false, error: "Invalid JSON body" });
  }

  // Postgres unique violation (email or phone already used)
  if (err.code === "23505") {
    const field = /phone/.test(err.constraint || "") ? "phone" : "email";
    return res.status(409).json({ success: false, error: `${field} is already registered` });
  }

  console.error(err);
  return res.status(500).json({ success: false, error: "Something went wrong, please try again" });
};

module.exports = errorHandlerMiddleware;
