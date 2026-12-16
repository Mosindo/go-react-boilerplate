/* Shared helpers for the API smoke test and the web E2E test (Node 20+). */
const zlib = require("zlib");

const API_URL = (process.env.E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(/\/+$/, "");

function assert(condition, message) {
  if (!condition) {
    throw new Error(message);
  }
}

function randomName() {
  const letters = "abcdefghijklmnopqrstuvwxyz";
  let name = "";
  for (let i = 0; i < 7; i++) {
    name += letters[Math.floor(Math.random() * letters.length)];
  }
  return name[0].toUpperCase() + name.slice(1);
}

function uniqueEmail(prefix) {
  return `${prefix}_${Date.now()}_${Math.floor(Math.random() * 1e6)}@e2e.meetsme.test`;
}

/** Minimal PNG encoder (RGB gradient) so tests need no image fixtures. */
function gradientPng(width = 320, height = 400, seed = 0) {
  const raw = Buffer.alloc((width * 3 + 1) * height);
  for (let y = 0; y < height; y++) {
    const row = y * (width * 3 + 1);
    raw[row] = 0;
    for (let x = 0; x < width; x++) {
      const i = row + 1 + x * 3;
      raw[i] = (200 + seed * 13) % 256;
      raw[i + 1] = Math.floor((y / height) * 180);
      raw[i + 2] = Math.floor((x / width) * 200);
    }
  }
  const chunk = (type, data) => {
    const len = Buffer.alloc(4);
    len.writeUInt32BE(data.length);
    const body = Buffer.concat([Buffer.from(type), data]);
    const crc = Buffer.alloc(4);
    crc.writeUInt32BE(zlib.crc32(body) >>> 0);
    return Buffer.concat([len, body, crc]);
  };
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(width, 0);
  ihdr.writeUInt32BE(height, 4);
  ihdr[8] = 8; // bit depth
  ihdr[9] = 2; // RGB
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", ihdr),
    chunk("IDAT", zlib.deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

async function api(path, { method = "GET", token, body, form } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API_URL}${path}`, { method, headers, body: form ?? (body !== undefined ? JSON.stringify(body) : undefined) });
  const text = await res.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = text;
  }
  return { status: res.status, data };
}

async function expectStatus(promise, status, label) {
  const res = await promise;
  assert(res.status === status, `${label}: expected ${status}, got ${res.status} ${JSON.stringify(res.data)}`);
  return res.data;
}

function birthdate(age) {
  const d = new Date();
  d.setFullYear(d.getFullYear() - age);
  d.setDate(d.getDate() - 20);
  return d.toISOString().slice(0, 10);
}

/** Creates a complete profile (account, profile, location, photo) through the API. */
async function createMember({ firstName, gender, interestedIn, age = 30, lat = 48.8566, lon = 2.3522 }) {
  const email = uniqueEmail(firstName.toLowerCase());
  const auth = await expectStatus(api("/auth/register", { method: "POST", body: { email, password: "Password123" } }), 201, "register");
  const token = auth.accessToken;
  await expectStatus(
    api("/profile/me", {
      method: "PUT",
      token,
      body: { firstName, birthdate: birthdate(age), gender, bio: "Profil de test E2E", relationshipGoal: "long_term", interests: ["hiking", "coffee"], interestedIn }
    }),
    200,
    "profile"
  );
  await expectStatus(api("/profile/me/location", { method: "PUT", token, body: { latitude: lat, longitude: lon, city: "Paris" } }), 200, "location");
  const form = new FormData();
  form.append("photo", new Blob([gradientPng(320, 400, firstName.length)], { type: "image/png" }), "photo.png");
  await expectStatus(api("/profile/me/photos", { method: "POST", token, form }), 201, "photo");
  return { email, token, id: auth.user.id, firstName };
}

module.exports = { API_URL, api, assert, birthdate, createMember, expectStatus, gradientPng, randomName, uniqueEmail };
