import { getTokens, refreshAccessToken, setTokens } from "../session";

// jest.mock calls are hoisted above imports by babel-jest.
jest.mock("expo-secure-store", () => ({
  setItemAsync: jest.fn(() => Promise.resolve()),
  deleteItemAsync: jest.fn(() => Promise.resolve()),
  getItemAsync: jest.fn(() => Promise.resolve(null))
}));

function response(status: number, body?: unknown): Response {
  return { status, ok: status >= 200 && status < 300, json: () => Promise.resolve(body) } as Response;
}

describe("refreshAccessToken", () => {
  beforeEach(async () => {
    await setTokens({ accessToken: "old-access", refreshToken: "refresh-1" });
  });

  it("shares a single in-flight refresh between concurrent callers", async () => {
    const fetcher = jest.fn(() => Promise.resolve(response(200, { accessToken: "new-access", refreshToken: "refresh-2" })));
    const [a, b, c] = await Promise.all([refreshAccessToken(fetcher), refreshAccessToken(fetcher), refreshAccessToken(fetcher)]);
    expect(fetcher).toHaveBeenCalledTimes(1);
    expect([a, b, c]).toEqual(["new-access", "new-access", "new-access"]);
    expect(getTokens()).toEqual({ accessToken: "new-access", refreshToken: "refresh-2" });
  });

  it("signs out when the refresh token is rejected", async () => {
    const fetcher = jest.fn(() => Promise.resolve(response(401, { code: "invalid_refresh_token" })));
    await expect(refreshAccessToken(fetcher)).resolves.toBeNull();
    expect(getTokens()).toBeNull();
  });

  it("keeps the session on transient server errors", async () => {
    const fetcher = jest.fn(() => Promise.resolve(response(503)));
    await expect(refreshAccessToken(fetcher)).resolves.toBeNull();
    expect(getTokens()?.refreshToken).toBe("refresh-1");
  });
});
