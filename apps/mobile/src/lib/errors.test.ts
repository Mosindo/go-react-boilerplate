import assert from "node:assert/strict";
import { test } from "node:test";
import { errorCode, errorMessage } from "./errors.ts";

test("known codes are translated", () => {
  assert.equal(errorMessage({ code: "email_taken" }), "Un compte existe déjà avec cet e-mail.");
});

test("unknown errors fall back to a generic message", () => {
  assert.equal(errorMessage(new Error("boom"), "fallback"), "fallback");
  assert.equal(errorCode("nope"), null);
});
