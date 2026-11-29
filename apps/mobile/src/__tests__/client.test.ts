import { api, ApiError } from "../api/client";
import { sessionStore } from "../store/session";

jest.mock("expo-secure-store", () => ({
  setItemAsync: jest.fn(async () => undefined),
  getItemAsync: jest.fn(async () => null),
  deleteItemAsync: jest.fn(async () => undefined)
}));

function jsonResponse(status: number, body: unknown) {
  return { ok: status >= 200 && status < 300, status, text: async () => JSON.stringify(body) } as Response;
}

const user = { id: "u1", email: "a@b.c", createdAt: "2026-01-01T00:00:00Z" };

describe("api client", () => {
  beforeEach(async () => {
    await sessionStore.set({ accessToken: "old", refreshToken: "r1", user });
  });

  it("refreshes once on 401 and retries with the new token", async () => {
    const calls: { url: string; auth?: string }[] = [];
    global.fetch = jest.fn(async (url: RequestInfo | URL, init?: RequestInit) => {
      const headers = (init?.headers ?? {}) as Record<string, string>;
      calls.push({ url: String(url), auth: headers.Authorization });
      if (String(url).endsWith("/auth/refresh")) {
        return jsonResponse(200, { accessToken: "new", refreshToken: "r2", user });
      }
      return headers.Authorization === "Bearer new" ? jsonResponse(200, { ok: true }) : jsonResponse(401, { code: "unauthorized" });
    }) as typeof fetch;

    const [a, b] = await Promise.all([api<{ ok: boolean }>("/matches"), api<{ ok: boolean }>("/discover")]);
    expect(a.ok && b.ok).toBe(true);
    expect(calls.filter((c) => c.url.endsWith("/auth/refresh"))).toHaveLength(1);
    expect(sessionStore.get()?.refreshToken).toBe("r2");
  });

  it("clears the session when refresh fails", async () => {
    global.fetch = jest.fn(async (url: RequestInfo | URL) =>
      String(url).endsWith("/auth/refresh") ? jsonResponse(401, { code: "invalid_refresh_token" }) : jsonResponse(401, {})
    ) as typeof fetch;
    await expect(api("/matches")).rejects.toBeInstanceOf(ApiError);
    expect(sessionStore.get()).toBeNull();
  });

  it("maps error codes to French copy", async () => {
    global.fetch = jest.fn(async () => jsonResponse(409, { code: "email_exists", error: "email already exists" })) as typeof fetch;
    await expect(api("/auth/register", { method: "POST", body: {}, auth: false })).rejects.toThrow("Un compte existe déjà avec cet email.");
  });
});
