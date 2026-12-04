/* Shared helpers for the end-to-end scripts (Node 20+, no dependencies). */
const zlib = require("zlib");

const API = (process.env.E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(
  /\/+$/,
  ""
);
const PASSWORD = "Password123";

function assert(condition, message) {
  if (!condition) throw new Error(message);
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

/** Generates a valid RGB PNG (gradient) of the given size. */
function makePng(width = 480, height = 640, seed = 0) {
  const chunk = (type, data) => {
    const len = Buffer.alloc(4);
    len.writeUInt32BE(data.length);
    const body = Buffer.concat([Buffer.from(type), data]);
    const crc = Buffer.alloc(4);
    crc.writeUInt32BE(crc32(body));
    return Buffer.concat([len, body, crc]);
  };
  const header = Buffer.alloc(13);
  header.writeUInt32BE(width, 0);
  header.writeUInt32BE(height, 4);
  header[8] = 8; // bit depth
  header[9] = 2; // RGB
  const raw = Buffer.alloc((width * 3 + 1) * height);
  for (let y = 0; y < height; y++) {
    const row = y * (width * 3 + 1);
    for (let x = 0; x < width; x++) {
      raw[row + 1 + x * 3] = (200 + seed * 13) % 256;
      raw[row + 2 + x * 3] = Math.floor((y / height) * 180);
      raw[row + 3 + x * 3] = Math.floor((x / width) * 200);
    }
  }
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", header),
    chunk("IDAT", zlib.deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

async function api(path, { method = "GET", token, body, form } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API}${path}`, {
    method,
    headers,
    body: form ?? (body !== undefined ? JSON.stringify(body) : undefined)
  });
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

function uniqueEmail(prefix) {
  return `${prefix}.${Date.now()}.${Math.floor(Math.random() * 1e6)}@e2e.lueur.test`;
}

function birthdate(age) {
  const d = new Date();
  d.setFullYear(d.getFullYear() - age);
  d.setDate(d.getDate() - 10);
  return d.toISOString().slice(0, 10);
}

/** Creates a complete profile through the API and returns its session. */
async function createMember({ prefix, firstName, gender, interestedIn, age = 30, lat, lon }) {
  const email = uniqueEmail(prefix);
  const session = await expectStatus(
    api("/auth/register", { method: "POST", body: { email, password: PASSWORD } }),
    201,
    "register"
  );
  const token = session.accessToken;
  await expectStatus(
    api("/me/profile", {
      method: "PUT",
      token,
      body: {
        firstName,
        birthdate: birthdate(age),
        gender,
        bio: `Bonjour, moi c'est ${firstName}.`,
        jobTitle: "",
        city: "",
        interestIds: [1, 2]
      }
    }),
    200,
    "profile"
  );
  await expectStatus(
    api("/me/preferences", { method: "PUT", token, body: { interestedIn, ageMin: 18, ageMax: 99, maxDistanceKm: 50 } }),
    200,
    "preferences"
  );
  await expectStatus(
    api("/me/location", { method: "PUT", token, body: { latitude: lat, longitude: lon, city: "Testville" } }),
    200,
    "location"
  );
  const form = new FormData();
  form.append("photo", new Blob([makePng(480, 640, firstName.length)], { type: "image/png" }), "photo.png");
  await expectStatus(api("/me/photos", { method: "POST", token, form }), 200, "photo");
  return { email, token, id: session.user.id, firstName };
}

module.exports = { API, PASSWORD, api, assert, birthdate, createMember, expectStatus, makePng, uniqueEmail };
