import { api } from "../api/client";
import { getTokens, refreshTokens, setSession, tokenExpiry } from "../api/session";

function fakeJwt(payload: object): string {
  const encode = (v: object) =>
    Buffer.from(JSON.stringify(v)).toString("base64").replace(/=+$/, "").replace(/\+/g, "-").replace(/\//g, "_");
  return `${encode({ alg: "HS256", typ: "JWT" })}.${encode(payload)}.signature`;
}

describe("tokenExpiry", () => {
  it("reads the exp claim in milliseconds", () => {
    expect(tokenExpiry(fakeJwt({ exp: 1_800_000_000, uid: "ü-ser" }))).toBe(1_800_000_000_000);
  });

  it("returns 0 for malformed tokens", () => {
    expect(tokenExpiry("not-a-jwt")).toBe(0);
    expect(tokenExpiry(fakeJwt({ uid: "x" }))).toBe(0);
  });
});

describe("session resilience", () => {
  const expired = { accessToken: fakeJwt({ exp: 1 }), refreshToken: "r1" };
  const respond = (status: number, body: object = {}) =>
    ({ ok: status < 400, status, json: async () => body, text: async () => JSON.stringify(body) }) as Response;
  const mockFetch = (handler: (url: string) => Promise<Response>) => {
    globalThis.fetch = jest.fn((url: unknown) => handler(String(url))) as unknown as typeof fetch;
  };
  const realFetch = globalThis.fetch;

  beforeEach(() => setSession(expired));
  afterEach(async () => {
    globalThis.fetch = realFetch;
    await setSession(null);
  });

  it("keeps the session when the refresh fails for a passing reason", async () => {
    mockFetch(async (url) => respond(url.endsWith("/auth/refresh") ? 503 : 401));
    await expect(api("/me")).rejects.toMatchObject({ code: "network" });
    expect(getTokens()).toEqual(expired);
  });

  it("ends the session when the refresh token is rejected", async () => {
    mockFetch(async () => respond(401, { code: "unauthorized" }));
    await expect(api("/me")).rejects.toMatchObject({ status: 401 });
    expect(getTokens()).toBeNull();
  });

  it("does not revive a session closed while it was being refreshed", async () => {
    let answer: (r: Response) => void = () => undefined;
    mockFetch(() => new Promise((resolve) => (answer = resolve)));
    const refresh = refreshTokens();
    await setSession(null);
    answer(respond(200, { accessToken: "a2", refreshToken: "r2" }));
    expect(await refresh).toBeNull();
    expect(getTokens()).toBeNull();
  });
});
