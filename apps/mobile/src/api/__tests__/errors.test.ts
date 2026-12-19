import { ApiError, errorMessage, isApiError } from "../errors";

describe("errorMessage", () => {
  it("maps API codes to French messages", () => {
    expect(errorMessage(new ApiError(409, "email_exists", "x"))).toContain("existe déjà");
    expect(errorMessage(new ApiError(400, "underage", "x"))).toContain("majeures");
  });

  it("falls back for unknown codes and foreign errors", () => {
    expect(errorMessage(new ApiError(418, "teapot", "x"), "fallback")).toBe("fallback");
    expect(errorMessage(new Error("boom"), "fallback")).toBe("fallback");
  });

  it("detects codes", () => {
    expect(isApiError(new ApiError(409, "already_swiped", "x"), "already_swiped")).toBe(true);
    expect(isApiError(new Error("x"), "already_swiped")).toBe(false);
  });
});
