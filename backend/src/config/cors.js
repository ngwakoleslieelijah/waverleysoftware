const cors = require("cors");
const { env } = require("./env");

const corsPolicy = cors({
  origin: [env.UI_URL || "http://localhost:5173", env.API_URL || "http://localhost:5007"],
  methods: ["GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"],
  allowedHeaders: [
    "Content-Type",
    "Accept",
    "Origin",
    "X-CSRF-Token",
    "Authorization",
    "X-Requested-With",
    "Access-Control-Allow-Headers",
    "Access-Control-Request-Method",
    "Access-Control-Request-Headers"
  ],
  exposedHeaders: ["Set-Cookie"],
  credentials: true,
  preflightContinue: false,
  optionsSuccessStatus: 204,
  maxAge: 86400 // 24 hours
});

module.exports = { corsPolicy };
