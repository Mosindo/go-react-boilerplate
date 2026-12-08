/* Shared helpers for the API smoke test and the web E2E test (Node >= 20). */
const zlib = require("zlib");

const API_URL = (process.env.E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(/\/+$/, "");
const PASSWORD = "Password123";

function uniqueEmail(prefix) {
  return `${prefix}.${Date.now()}.${Math.floor(Math.random() * 1e6)}@e2e.lueur.test`;
}

async function api(path, { method = "GET", body, token, form } = {}) {
  const headers = { Accept: "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;
  let payload;
  if (form) {
    payload = form;
  } else if (body !== undefined) {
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

function expectStatus(res, status, label) {
  if (res.status !== status) {
    throw new Error(`${label}: expected HTTP ${status}, got ${res.status} ${JSON.stringify(res.data)}`);
  }
  return res.data;
}

// Minimal PNG encoder so tests do not need binary fixtures.
function crc32(buf) {
  let c;
  let crc = 0xffffffff;
  for (let n = 0; n < buf.length; n++) {
    c = (crc ^ buf[n]) & 0xff;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    crc = (crc >>> 8) ^ c;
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

function png(width, height, [r, g, b] = [180, 71, 92]) {
  const raw = Buffer.alloc((width * 3 + 1) * height);
  for (let y = 0; y < height; y++) {
    const row = y * (width * 3 + 1);
    raw[row] = 0;
    for (let x = 0; x < width; x++) {
      const i = row + 1 + x * 3;
      raw[i] = (r + x) & 255;
      raw[i + 1] = (g + y) & 255;
      raw[i + 2] = b;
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
    chunk("IDAT", zlib.deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

async function register(prefix) {
  const email = uniqueEmail(prefix);
  const session = expectStatus(await api("/auth/register", { method: "POST", body: { email, password: PASSWORD } }), 201, "register");
  return { ...session, email };
}

/** Registers a user and completes the profile with one photo. */
async function createCompleteUser(prefix, { firstName, birthdate, gender, interestedIn, latitude, longitude }) {
  const s = await register(prefix);
  const token = s.accessToken;
  expectStatus(
    await api("/me/profile", {
      method: "PUT",
      token,
      body: { firstName, birthdate, gender, bio: `Hello from ${firstName}`, city: "Testville" }
    }),
    200,
    "profile"
  );
  expectStatus(
    await api("/me/preferences", { method: "PUT", token, body: { interestedIn, ageMin: 18, ageMax: 99, maxDistanceKm: 100 } }),
    200,
    "preferences"
  );
  if (latitude !== undefined) {
    expectStatus(await api("/me/location", { method: "PUT", token, body: { latitude, longitude } }), 204, "location");
  }
  const form = new FormData();
  form.append("photo", new Blob([png(400, 500)], { type: "image/png" }), "photo.png");
  expectStatus(await api("/me/photos", { method: "POST", token, form }), 201, "photo upload");
  return s;
}

async function deleteUser(session) {
  if (!session) return;
  await api("/me", { method: "DELETE", token: session.accessToken, body: { password: PASSWORD } });
}

module.exports = { API_URL, PASSWORD, api, expectStatus, png, register, createCompleteUser, deleteUser, uniqueEmail };
