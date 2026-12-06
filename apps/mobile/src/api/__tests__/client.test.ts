import { ApiError, request, setSessionBridge } from "../client";

jest.mock("../../config", () => ({ API_BASE_URL: "http://api.test" }));

function jsonResponse(status: number, body: unknown): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
    text: async () => JSON.stringify(body)
  } as unknown as Response;
}

describe("api client", () => {
  const fetchMock = jest.fn();

  beforeEach(() => {
    fetchMock.mockReset();
    global.fetch = fetchMock as unknown as typeof fetch;
  });

  afterEach(() => setSessionBridge(null));

  it("refreshes once on 401 and retries with the new token, even for concurrent calls", async () => {
    let token = "expired";
    const refresh = jest.fn(async () => {
      token = "fresh";
      return token;
    });
    setSessionBridge({ getAccessToken: () => token, refresh });

    fetchMock.mockImplementation(async (_url: string, init: RequestInit) => {
      const auth = (init.headers as Record<string, string>).Authorization;
      return auth === "Bearer fresh"
        ? jsonResponse(200, { ok: true })
        : jsonResponse(401, { code: "invalid_token", error: "no" });
    });

    const results = await Promise.all([request<{ ok: boolean }>("/a"), request<{ ok: boolean }>("/b")]);
    expect(results).toEqual([{ ok: true }, { ok: true }]);
    expect(refresh).toHaveBeenCalledTimes(1);
  });

  it("surfaces server error codes and messages", async () => {
    setSessionBridge({ getAccessToken: () => "t", refresh: async () => null });
    fetchMock.mockResolvedValue(jsonResponse(409, { code: "already_swiped", error: "Déjà fait" }));
    await expect(request("/x")).rejects.toMatchObject({ status: 409, code: "already_swiped", message: "Déjà fait" });
  });

  it("maps network failures to a friendly error", async () => {
    fetchMock.mockRejectedValue(new TypeError("Network request failed"));
    const error = await request("/x", { auth: false }).catch((e: unknown) => e);
    expect(error).toBeInstanceOf(ApiError);
    expect((error as ApiError).code).toBe("network_error");
  });
});
