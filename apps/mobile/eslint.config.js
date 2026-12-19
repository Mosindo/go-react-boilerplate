// https://docs.expo.dev/guides/using-eslint/
const { defineConfig } = require("eslint/config");
const expoConfig = require("eslint-config-expo/flat");

module.exports = defineConfig([
  expoConfig,
  {
    ignores: ["dist/*", ".expo/*", "node_modules/*"]
  },
  {
    rules: { "no-console": ["warn", { allow: ["warn", "error"] }] }
  },
  {
    files: ["**/*.ts", "**/*.tsx"],
    rules: { "@typescript-eslint/no-explicit-any": "error" }
  },
  {
    files: ["scripts/**/*.js", "e2e/**/*.js", "*.config.js"],
    languageOptions: { globals: { Buffer: "readonly", process: "readonly", require: "readonly", module: "writable" } },
    rules: { "no-console": "off" }
  }
]);
