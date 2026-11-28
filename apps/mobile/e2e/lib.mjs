// Shared helpers for the end-to-end scripts (Node 20+, no dependencies).
import { deflateSync } from "node:zlib";
import { randomBytes } from "node:crypto";

export const API_URL = (process.env.E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(/\/+$/, "");
export const PASSWORD = "Password123";

export function assert(condition, message) {
  if (!condition) throw new Error(`Assertion failed: ${message}`);
}

export function uniqueEmail(prefix) {
  return `${prefix}_${Date.now()}_${randomBytes(3).toString("hex")}@e2e.braise.test`;
}

export async function api(path, { method = "GET", token, body, form } = {}) {
  const headers = { Accept: "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;
  let payload;
  if (form) payload = form;
  else if (body !== undefined) {
    headers["Content-Type"] = "application/json";
    payload = JSON.stringify(body);
  }
  const response = await fetch(`${API_URL}${path}`, { method, headers, body: payload });
  const text = await response.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = text;
  }
  return { status: response.status, data };
}

export async function expectStatus(promise, status, label) {
  const res = await promise;
  assert(res.status === status, `${label}: expected ${status}, got ${res.status} ${JSON.stringify(res.data)}`);
  return res.data;
}

const crcTable = (() => {
  const table = new Uint32Array(256);
  for (let n = 0; n < 256; n++) {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    table[n] = c >>> 0;
  }
  return table;
})();

function crc32(buf) {
  let c = 0xffffffff;
  for (const b of buf) c = crcTable[(c ^ b) & 0xff] ^ (c >>> 8);
  return (c ^ 0xffffffff) >>> 0;
}

function chunk(type, data) {
  const len = Buffer.alloc(4);
  len.writeUInt32BE(data.length);
  const typed = Buffer.concat([Buffer.from(type, "ascii"), data]);
  const crc = Buffer.alloc(4);
  crc.writeUInt32BE(crc32(typed));
  return Buffer.concat([len, typed, crc]);
}

/** Generates a valid RGB PNG (gradient) of the given size. */
export function makePng(width = 480, height = 600, hue = 0) {
  const raw = Buffer.alloc((width * 3 + 1) * height);
  for (let y = 0; y < height; y++) {
    const row = y * (width * 3 + 1);
    raw[row] = 0;
    for (let x = 0; x < width; x++) {
      const i = row + 1 + x * 3;
      raw[i] = (200 + hue) & 0xff;
      raw[i + 1] = Math.floor((x / width) * 160);
      raw[i + 2] = Math.floor((y / height) * 200);
    }
  }
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(width, 0);
  ihdr.writeUInt32BE(height, 4);
  ihdr[8] = 8;
  ihdr[9] = 2;
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", ihdr),
    chunk("IDAT", deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

/** Registers and fully onboards a member through the API. */
export async function createMember({ name, gender, interestedIn, latitude, longitude, birthdate = "1993-04-21" }) {
  const email = uniqueEmail(name.toLowerCase());
  const auth = await expectStatus(api("/auth/register", { method: "POST", body: { email, password: PASSWORD } }), 201, `register ${name}`);
  const token = auth.accessToken;
  await expectStatus(
    api("/profile/me", {
      method: "PATCH",
      token,
      body: { firstName: name, birthdate, gender, bio: `Bonjour, moi c'est ${name}.`, interestIds: [1, 9, 17] }
    }),
    200,
    `profile ${name}`
  );
  await expectStatus(
    api("/profile/me/preferences", {
      method: "PUT",
      token,
      body: { interestedIn, ageMin: 18, ageMax: 99, maxDistanceKm: 50, showDistance: true, discoverable: true }
    }),
    200,
    `preferences ${name}`
  );
  await expectStatus(api("/profile/me/location", { method: "PUT", token, body: { latitude, longitude } }), 200, `location ${name}`);
  const form = new FormData();
  form.append("photo", new Blob([makePng(480, 600, name.length * 20)], { type: "image/png" }), "photo.png");
  await expectStatus(api("/profile/me/photos", { method: "POST", token, form }), 201, `photo ${name}`);
  return { id: auth.user.id, email, token, refreshToken: auth.refreshToken, name };
}

/** Random point so that concurrent runs never see each other. */
export function randomArea() {
  return { latitude: 20 + Math.random() * 30, longitude: -100 + Math.random() * 60 };
}
