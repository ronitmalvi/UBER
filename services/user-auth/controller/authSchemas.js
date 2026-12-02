const { z } = require("zod");

const email = z
  .string()
  .trim()
  .toLowerCase()
  .pipe(z.email({ message: "Invalid email" }));

const registerSchema = z.object({
  name: z.string().trim().min(2).max(100),
  email,
  phone: z
    .string()
    .trim()
    .regex(/^\+?[0-9]{10,15}$/, "Phone must be 10-15 digits, optional leading +"),
  // bcrypt only uses the first 72 bytes
  password: z.string().min(8, "Password must be at least 8 characters").max(72),
  role: z
    .string()
    .trim()
    .toUpperCase()
    .pipe(z.enum(["RIDER", "DRIVER"])),
});

const loginSchema = z.object({
  email,
  password: z.string().min(1).max(72),
});

const refreshSchema = z.object({
  refresh_token: z.string().min(20),
});

module.exports = { registerSchema, loginSchema, refreshSchema };
