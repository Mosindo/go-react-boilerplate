// Shared helpers for the E2E scripts (Node 20+, no extra dependency).
const { Buffer } = require("buffer");
const zlib = require("zlib");

const API_BASE_URL = (process.env.E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(/\/+$/, "");
const PASSWORD = "Password123";

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

function uniqueEmail(prefix) {
  return `${prefix}_${Date.now()}_${Math.floor(Math.random() * 1e6)}@e2e.lueur.invalid`;
}

/** Letters-only random first name (the API rejects digits in names). */
function uniqueName(base) {
  const letters = "abcdefghijklmnopqrstuvwxyz";
  let suffix = "";
  for (let i = 0; i < 6; i++) suffix += letters[Math.floor(Math.random() * letters.length)];
  return `${base}${suffix}`;
}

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
  const body = Buffer.concat([Buffer.from(type), data]);
  const crc = Buffer.alloc(4);
  crc.writeUInt32BE(crc32(body));
  return Buffer.concat([len, body, crc]);
}

/** Generates a valid RGB PNG with a colour gradient. */
function makePng(width = 480, height = 600, hue = 0) {
  const raw = Buffer.alloc((width * 3 + 1) * height);
  for (let y = 0; y < height; y++) {
    const row = y * (width * 3 + 1);
    raw[row] = 0;
    for (let x = 0; x < width; x++) {
      const i = row + 1 + x * 3;
      raw[i] = (200 + hue + (x * 55) / width) & 0xff;
      raw[i + 1] = (90 + (y * 80) / height) & 0xff;
      raw[i + 2] = (110 + hue / 2) & 0xff;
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

async function api(path, { method = "GET", body, token, form } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API_BASE_URL}${path}`, {
    method,
    headers,
    body: form ?? (body !== undefined ? JSON.stringify(body) : undefined)
  });
  const text = await res.text();
  let payload = null;
  try {
    payload = text ? JSON.parse(text) : null;
  } catch {
    payload = text;
  }
  return { status: res.status, payload };
}

async function expectStatus(promise, status, label) {
  const res = await promise;
  assert(res.status === status, `${label}: expected ${status}, got ${res.status} ${JSON.stringify(res.payload)}`);
  return res.payload;
}

async function createMember({ name, gender, interestedIn, birthdate = "1994-05-06", latitude, longitude }) {
  const email = uniqueEmail(name.toLowerCase());
  const auth = await expectStatus(
    api("/auth/register", { method: "POST", body: { email, password: PASSWORD } }),
    201,
    `register ${name}`
  );
  const token = auth.accessToken;
  await expectStatus(
    api("/me/profile", {
      method: "PUT",
      token,
      body: {
        firstName: name,
        birthdate,
        gender,
        bio: `Profil de test E2E (${name}).`,
        jobTitle: "",
        city: "Testville",
        interestIds: [1, 2]
      }
    }),
    200,
    `profile ${name}`
  );
  await expectStatus(
    api("/me/preferences", { method: "PUT", token, body: { interestedIn, minAge: 18, maxAge: 99, maxDistanceKm: 50 } }),
    200,
    `preferences ${name}`
  );
  if (latitude !== undefined) {
    await expectStatus(api("/me/location", { method: "PUT", token, body: { latitude, longitude } }), 200, `location ${name}`);
  }
  const form = new FormData();
  form.append("photo", new Blob([makePng(480, 600, gender === "man" ? 40 : 0)], { type: "image/png" }), "photo.png");
  await expectStatus(api("/me/photos", { method: "POST", token, form }), 201, `photo ${name}`);
  return { email, token, id: auth.user.id, name };
}

module.exports = { API_BASE_URL, PASSWORD, api, assert, createMember, expectStatus, makePng, uniqueEmail, uniqueName };
