// https://docs.expo.dev/guides/using-eslint/
const { defineConfig } = require("eslint/config");
const expoConfig = require("eslint-config-expo/flat");
const globals = require("globals");

module.exports = defineConfig([
  expoConfig,
  {
    ignores: ["dist/*", ".expo/*", "node_modules/*", ".e2e/*"]
  },
  {
    rules: {
      "no-console": ["warn", { allow: ["warn", "error"] }]
    }
  },
  {
    files: ["**/*.ts", "**/*.tsx"],
    rules: {
      "@typescript-eslint/no-explicit-any": "error"
    }
  },
  {
    // Node programs (dev tooling and end-to-end tests), not app code.
    files: ["scripts/**/*.js", "e2e/**/*.mjs"],
    languageOptions: { globals: globals.node },
    rules: { "no-console": "off" }
  }
]);
