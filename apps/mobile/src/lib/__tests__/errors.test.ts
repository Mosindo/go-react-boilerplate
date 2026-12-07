import { ApiError } from "../../api/client";
import { errorCode, errorMessage } from "../errors";

describe("errorMessage", () => {
  it("maps known API codes to French messages", () => {
    expect(errorMessage(new ApiError(409, "email_exists", "an account already exists"))).toBe("Un compte existe déjà avec cet e-mail.");
    expect(errorCode(new ApiError(400, "too_young", "x"))).toBe("too_young");
  });

  it("never leaks server internals", () => {
    expect(errorMessage(new ApiError(500, "internal_error", "pq: relation does not exist"))).toBe("Une erreur est survenue. Réessayez.");
    expect(errorMessage(new Error("boom"))).toBe("Une erreur est survenue. Réessayez.");
  });
});
