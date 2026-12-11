/* Shared helpers for the API smoke test and the UI end-to-end test (Node 20+). */
const zlib = require("node:zlib");

const API_URL = (process.env.E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(/\/+$/, "");
const PASSWORD = "Password123";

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
  const body = Buffer.concat([Buffer.from(type, "ascii"), data]);
  const crc = Buffer.alloc(4);
  crc.writeUInt32BE(crc32(body));
  return Buffer.concat([len, body, crc]);
}

/** Generates a valid gradient PNG (no external dependency). */
function makePng(width = 480, height = 640, hue = 0) {
  const raw = Buffer.alloc((width * 4 + 1) * height);
  for (let y = 0; y < height; y++) {
    const row = y * (width * 4 + 1);
    raw[row] = 0;
    for (let x = 0; x < width; x++) {
      const i = row + 1 + x * 4;
      raw[i] = (200 + hue + (x * 55) / width) & 0xff;
      raw[i + 1] = (80 + (y * 100) / height) & 0xff;
      raw[i + 2] = (120 + hue) & 0xff;
      raw[i + 3] = 255;
    }
  }
  const header = Buffer.alloc(13);
  header.writeUInt32BE(width, 0);
  header.writeUInt32BE(height, 4);
  header[8] = 8;
  header[9] = 6;
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", header),
    chunk("IDAT", zlib.deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

function assert(condition, message) {
  if (!condition) {
    throw new Error(message);
  }
}

async function api(method, path, { token, body, form } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const response = await fetch(`${API_URL}${path}`, {
    method,
    headers,
    body: form ?? (body !== undefined ? JSON.stringify(body) : undefined)
  });
  const text = await response.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = text;
  }
  return { status: response.status, data };
}

async function expectStatus(expected, method, path, options) {
  const res = await api(method, path, options);
  assert(res.status === expected, `${method} ${path}: expected ${expected}, got ${res.status} ${JSON.stringify(res.data)}`);
  return res.data;
}

function uniqueEmail(prefix) {
  return `${prefix}_${Date.now()}_${Math.floor(Math.random() * 1e6)}@lueur-e2e.dev`;
}

/** A random spot so test members never meet seeded or previous test members. */
function randomSpot() {
  return { latitude: Math.round((Math.random() * 100 - 50) * 100) / 100, longitude: Math.round((Math.random() * 300 - 150) * 100) / 100 };
}

async function createMember({ firstName, gender, interestedIn, spot, interestIds = [1, 4] }) {
  const email = uniqueEmail(firstName.toLowerCase());
  const auth = await expectStatus(201, "POST", "/auth/register", { body: { email, password: PASSWORD } });
  const token = auth.accessToken;
  await expectStatus(200, "PUT", "/me/profile", {
    token,
    body: { firstName, birthdate: "1993-03-14", gender, bio: "Membre de test automatisé.", jobTitle: "Testeur", heightCm: null, city: "Testville", interestIds }
  });
  await expectStatus(200, "PUT", "/me/preferences", {
    token,
    body: { interestedIn, minAge: 18, maxAge: 99, maxDistanceKm: 25, discoverable: true, showDistance: true, readReceipts: true }
  });
  const form = new FormData();
  form.append("photo", new Blob([makePng(480, 640, 40)], { type: "image/png" }), "photo.png");
  await expectStatus(201, "POST", "/me/photos", { token, form });
  await expectStatus(204, "PUT", "/me/location", { token, body: spot });
  return { email, token, id: auth.user.id, firstName };
}

module.exports = { API_URL, PASSWORD, api, assert, createMember, expectStatus, makePng, randomSpot, uniqueEmail };
