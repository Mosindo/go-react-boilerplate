import { tokenExpiry } from "../api/session";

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
