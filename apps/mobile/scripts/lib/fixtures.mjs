// Shared helpers for the E2E scripts: tiny PNG generator and a minimal API
// client to create fully onboarded test accounts. No dependencies.
import { deflateSync } from "node:zlib";

export const API_URL = (process.env.E2E_API_URL ?? process.env.EXPO_PUBLIC_API_URL ?? "http://localhost:18080").replace(/\/+$/, "");
export const PASSWORD = "Password123";

function crc32(buf) {
  let crc = 0xffffffff;
  for (const b of buf) {
    crc ^= b;
    for (let k = 0; k < 8; k++) crc = crc & 1 ? 0xedb88320 ^ (crc >>> 1) : crc >>> 1;
  }
  return (crc ^ 0xffffffff) >>> 0;
}

function chunk(type, data) {
  const len = Buffer.alloc(4);
  len.writeUInt32BE(data.length);
  const td = Buffer.concat([Buffer.from(type), data]);
  const crc = Buffer.alloc(4);
  crc.writeUInt32BE(crc32(td));
  return Buffer.concat([len, td, crc]);
}

/** Returns a PNG buffer with a diagonal gradient between two RGB colors. */
export function gradientPng([r1, g1, b1], [r2, g2, b2], w = 600, h = 750) {
  const raw = Buffer.alloc((w * 3 + 1) * h);
  for (let y = 0; y < h; y++) {
    for (let x = 0; x < w; x++) {
      const t = (x / w + y / h) / 2;
      const o = y * (w * 3 + 1) + 1 + x * 3;
      raw[o] = r1 + (r2 - r1) * t;
      raw[o + 1] = g1 + (g2 - g1) * t;
      raw[o + 2] = b1 + (b2 - b1) * t;
    }
  }
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(w, 0);
  ihdr.writeUInt32BE(h, 4);
  ihdr[8] = 8;
  ihdr[9] = 2;
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", ihdr),
    chunk("IDAT", deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

export function randomLetters(n) {
  const letters = "abcdefghijklmnopqrstuvwxyz";
  return Array.from({ length: n }, () => letters[Math.floor(Math.random() * letters.length)]).join("");
}

export function uniqueEmail(prefix) {
  return `${prefix}_${Date.now()}_${randomLetters(4)}@hearth.test`;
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

export function expectStatus(res, status, label) {
  if (res.status !== status) {
    throw new Error(`${label}: expected ${status}, got ${res.status} ${JSON.stringify(res.data)}`);
  }
  return res.data;
}

/** Registers a user and completes the whole onboarding through the API. */
export async function createMember({ prefix, firstName, gender, interestedIn, latitude, longitude, color }) {
  const email = uniqueEmail(prefix);
  const auth = expectStatus(await request("/auth/register", { method: "POST", body: { email, password: PASSWORD } }), 201, `register ${prefix}`);
  const token = auth.accessToken;
  expectStatus(
    await request("/me/profile", {
      method: "PUT",
      token,
      body: { firstName, birthdate: "1993-02-14", gender, bio: `Bonjour, je suis ${firstName}.`, interestIds: [] }
    }),
    200,
    `profile ${prefix}`
  );
  expectStatus(
    await request("/me/preferences", { method: "PUT", token, body: { interestedIn, ageMin: 18, ageMax: 60, maxDistanceKm: 50 } }),
    200,
    `preferences ${prefix}`
  );
  const form = new FormData();
  form.append("photo", new Blob([gradientPng(color[0], color[1])], { type: "image/png" }), "photo.png");
  expectStatus(await request("/me/photos", { method: "POST", token, form }), 201, `photo ${prefix}`);
  expectStatus(await request("/me/location", { method: "PUT", token, body: { latitude, longitude } }), 200, `location ${prefix}`);
  return { email, token, userId: auth.user.id, firstName };
}
