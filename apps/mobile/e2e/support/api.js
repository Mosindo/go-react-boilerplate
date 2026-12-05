// Small API helpers shared by the smoke and web E2E scripts (Node 20+, no deps).
const zlib = require("zlib");

const API_URL = (process.env.E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(
  /\/+$/,
  ""
);
const PASSWORD = "Password123";

function uniqueEmail(prefix) {
  return `${prefix}_${Date.now()}_${Math.floor(Math.random() * 1e6)}@braise.test`;
}

function assert(condition, message) {
  if (!condition) {
    throw new Error(message);
  }
}

async function request(path, { method = "GET", body, token, form } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API_URL}${path}`, {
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

async function expectStatus(expected, path, options) {
  const res = await request(path, options);
  assert(
    res.status === expected,
    `${options?.method || "GET"} ${path}: expected ${expected}, got ${res.status} ${JSON.stringify(res.payload)}`
  );
  return res.payload;
}

/** Builds a valid RGB PNG (gradient) without any image library. */
function makePng(width = 320, height = 400, seed = 0) {
  const raw = Buffer.alloc((width * 3 + 1) * height);
  for (let y = 0; y < height; y++) {
    raw[y * (width * 3 + 1)] = 0;
    for (let x = 0; x < width; x++) {
      const o = y * (width * 3 + 1) + 1 + x * 3;
      raw[o] = (200 + seed * 13) & 0xff;
      raw[o + 1] = (x + seed * 31) & 0xff;
      raw[o + 2] = (y + 60) & 0xff;
    }
  }
  const crcTable = Array.from({ length: 256 }, (_, n) => {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    return c >>> 0;
  });
  const crc = (buf) => {
    let c = 0xffffffff;
    for (const b of buf) c = crcTable[(c ^ b) & 0xff] ^ (c >>> 8);
    return (c ^ 0xffffffff) >>> 0;
  };
  const chunk = (type, data) => {
    const len = Buffer.alloc(4);
    len.writeUInt32BE(data.length);
    const body = Buffer.concat([Buffer.from(type), data]);
    const sum = Buffer.alloc(4);
    sum.writeUInt32BE(crc(body));
    return Buffer.concat([len, body, sum]);
  };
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
  const auth = await expectStatus(201, "/auth/register", { method: "POST", body: { email, password: PASSWORD } });
  return { email, id: auth.user.id, token: auth.accessToken };
}

function birthdate(age) {
  const d = new Date();
  d.setFullYear(d.getFullYear() - age);
  d.setDate(d.getDate() - 20);
  return d.toISOString().slice(0, 10);
}

async function onboard(user, { firstName, gender, interestedIn, age, latitude, longitude, seed = 0 }) {
  await expectStatus(200, "/me/profile", {
    method: "PUT",
    token: user.token,
    body: { firstName, birthdate: birthdate(age), gender, bio: "Profil de test E2E", interests: ["hiking", "coffee"] }
  });
  await expectStatus(200, "/me/preferences", {
    method: "PUT",
    token: user.token,
    body: { interestedIn, ageMin: 18, ageMax: 60, maxDistanceKm: 10 }
  });
  await expectStatus(200, "/me/location", { method: "PUT", token: user.token, body: { latitude, longitude } });
  const form = new FormData();
  form.append("photo", new Blob([makePng(320, 400, seed)], { type: "image/png" }), "photo.png");
  await expectStatus(201, "/me/photos", { method: "POST", token: user.token, form });
}

/** A random spot far from seeded demo profiles keeps runs isolated. */
function randomSpot() {
  return { latitude: -50 + Math.random() * 100, longitude: -160 + Math.random() * 320 };
}

module.exports = {
  API_URL,
  PASSWORD,
  assert,
  request,
  expectStatus,
  register,
  onboard,
  randomSpot,
  makePng,
  uniqueEmail
};
