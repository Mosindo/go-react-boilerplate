// https://docs.expo.dev/guides/using-eslint/
const { defineConfig } = require("eslint/config");
const expoConfig = require("eslint-config-expo/flat");

module.exports = defineConfig([
  expoConfig,
  {
    ignores: ["dist/*", ".expo/*", "node_modules/*"]
  },
  {
    files: ["**/*.ts", "**/*.tsx"],
    rules: {
      "@typescript-eslint/no-explicit-any": "error",
      "no-console": ["warn", { allow: ["warn", "error"] }]
    }
  },
  {
    files: ["scripts/**/*.js", "e2e/**/*.js", "eslint.config.js", "babel.config.js"],
    languageOptions: {
      sourceType: "commonjs",
      globals: { Buffer: "readonly", __dirname: "readonly", process: "readonly", require: "readonly", module: "writable", console: "readonly" }
    },
    rules: {
      "no-console": "off"
    }
  }
]);
