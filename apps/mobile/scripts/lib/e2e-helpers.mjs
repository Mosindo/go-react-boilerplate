// Shared helpers for the API smoke test and the web E2E test (Node 20+, no dependencies).
import { Buffer } from "node:buffer";
import { deflateSync } from "node:zlib";

export const API_URL = (process.env.E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(/\/+$/, "");
export const PASSWORD = "Password123";

export function uniqueEmail(prefix) {
  return `${prefix}.${Date.now()}.${Math.floor(Math.random() * 1e6)}@e2e.lueur.invalid`;
}

export function assert(condition, message) {
  if (!condition) throw new Error(`Assertion failed: ${message}`);
}

export async function request(path, { method = "GET", token, body, form } = {}) {
  const headers = { Accept: "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;
  let payload;
  if (form) payload = form;
  else if (body !== undefined) {
    headers["Content-Type"] = "application/json";
    payload = JSON.stringify(body);
  }
  const res = await fetch(`${API_URL}${path}`, { method, headers, body: payload });
  const text = await res.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = text;
  }
  return { status: res.status, data };
}

export async function expectStatus(promise, status, label) {
  const res = await promise;
  assert(res.status === status, `${label}: expected ${status}, got ${res.status} ${JSON.stringify(res.data)}`);
  return res.data;
}

/** Encodes a solid-colour RGB PNG (valid input for the photo pipeline). */
export function makePng(width = 400, height = 500, rgb = [200, 110, 80]) {
  const crcTable = Array.from({ length: 256 }, (_, n) => {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    return c >>> 0;
  });
  const crc32 = (buf) => {
    let c = 0xffffffff;
    for (const b of buf) c = crcTable[(c ^ b) & 0xff] ^ (c >>> 8);
    return (c ^ 0xffffffff) >>> 0;
  };
  const chunk = (type, data) => {
    const len = Buffer.alloc(4);
    len.writeUInt32BE(data.length);
    const td = Buffer.concat([Buffer.from(type), data]);
    const crc = Buffer.alloc(4);
    crc.writeUInt32BE(crc32(td));
    return Buffer.concat([len, td, crc]);
  };
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(width, 0);
  ihdr.writeUInt32BE(height, 4);
  ihdr[8] = 8; // bit depth
  ihdr[9] = 2; // RGB
  const row = Buffer.alloc(1 + width * 3);
  for (let x = 0; x < width; x++) row.set(rgb, 1 + x * 3);
  const raw = Buffer.concat(Array.from({ length: height }, () => row));
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", ihdr),
    chunk("IDAT", deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

export async function uploadPhoto(token, png = makePng()) {
  const form = new FormData();
  form.append("photo", new Blob([png], { type: "image/png" }), "photo.png");
  return request("/me/photos", { method: "POST", token, form });
}

/** Registers a member and completes a discoverable profile through the API. */
export async function createMember({ prefix, firstName, gender, interestedIn, latitude, longitude }) {
  const email = uniqueEmail(prefix);
  const session = await expectStatus(
    request("/auth/register", { method: "POST", body: { email, password: PASSWORD } }),
    201,
    `register ${prefix}`
  );
  const token = session.accessToken;
  await expectStatus(
    request("/me/profile", {
      method: "PUT",
      token,
      body: { firstName, birthdate: "1993-03-14", gender, bio: "Profil de test E2E", interestIds: [1, 2, 3] }
    }),
    200,
    `profile ${firstName}`
  );
  await expectStatus(
    request("/me/preferences", { method: "PUT", token, body: { interestedIn, minAge: 18, maxAge: 99, maxDistanceKm: 50 } }),
    200,
    `preferences ${firstName}`
  );
  await expectStatus(request("/me/location", { method: "PUT", token, body: { latitude, longitude } }), 204, `location ${firstName}`);
  await expectStatus(uploadPhoto(token, makePng(400, 500, [90, 60, 120])), 201, `photo ${firstName}`);
  return { email, token, id: session.user.id };
}
