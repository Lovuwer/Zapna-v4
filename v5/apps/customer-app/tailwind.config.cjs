const { tokens } = require("./src/theme/tailwind-tokens.cjs");

/** @type {import("tailwindcss").Config} */
module.exports = {
  content: ["./app/**/*.{ts,tsx}", "./src/**/*.{ts,tsx}"],
  presets: [require("nativewind/preset")],
  theme: { extend: tokens },
  plugins: []
};
