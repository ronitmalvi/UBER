const express = require("express");
const authenticate = require("../middleware/auth");
const validate = require("../middleware/validate");
const controller = require("../controller/authController");
const { registerSchema, loginSchema, refreshSchema } = require("../controller/authSchemas");

const router = express.Router();

router.post("/register", validate(registerSchema), controller.register);
router.post("/login", validate(loginSchema), controller.login);
router.post("/refresh", validate(refreshSchema), controller.refresh);
router.post("/logout", validate(refreshSchema), controller.logout);
router.get("/me", authenticate, controller.me);

module.exports = router;
