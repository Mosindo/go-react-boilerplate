import { api, ApiError, configureSession, mediaUrl } from "../client";

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });
}

describe("api client", () => {
  const fetchMock = jest.fn();
  let token = "old";

  beforeEach(() => {
    fetchMock.mockReset();
    global.fetch = fetchMock as unknown as typeof fetch;
    token = "old";
  });

  afterEach(() => configureSession(null));

  it("refreshes once on 401 and retries with the new token", async () => {
    const refresh = jest.fn(async () => {
      token = "new";
      return true;
    });
    const onUnauthorized = jest.fn();
    configureSession({ getAccessToken: () => token, refresh, onUnauthorized });
    fetchMock.mockImplementation(async (_url: string, init: RequestInit) => {
      const auth = (init.headers as Record<string, string>).Authorization;
      return auth === "Bearer new" ? json(200, { ok: true }) : json(401, { error: "expired", code: "unauthorized" });
    });

    const [a, b] = await Promise.all([api<{ ok: boolean }>("/me"), api<{ ok: boolean }>("/me/profile")]);
    expect(a.ok && b.ok).toBe(true);
    expect(refresh).toHaveBeenCalledTimes(1);
    expect(onUnauthorized).not.toHaveBeenCalled();
  });

  it("signs out when the refresh fails", async () => {
    const onUnauthorized = jest.fn();
    configureSession({ getAccessToken: () => token, refresh: async () => false, onUnauthorized });
    fetchMock.mockResolvedValue(json(401, { error: "expired", code: "unauthorized" }));
    await expect(api("/me")).rejects.toBeInstanceOf(ApiError);
    expect(onUnauthorized).toHaveBeenCalledTimes(1);
  });

  it("surfaces the API error code and message", async () => {
    configureSession(null);
    fetchMock.mockResolvedValue(json(409, { error: "already done", code: "already_swiped" }));
    await expect(api("/discovery/swipes", { method: "POST", body: {} })).rejects.toMatchObject({
      status: 409,
      code: "already_swiped",
      message: "already done"
    });
  });

  it("builds absolute media URLs", () => {
    expect(mediaUrl("/media/photos/x?sig=1")).toMatch(/^http.*\/media\/photos\/x\?sig=1$/);
    expect(mediaUrl("https://cdn.example/x.jpg")).toBe("https://cdn.example/x.jpg");
    expect(mediaUrl(null)).toBeUndefined();
  });
});
