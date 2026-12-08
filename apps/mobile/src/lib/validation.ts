export const MIN_AGE = 18;
export const MAX_AGE = 99;

export function ageOn(birthdate: Date, now: Date = new Date()): number {
  let age = now.getFullYear() - birthdate.getFullYear();
  const beforeBirthday =
    now.getMonth() < birthdate.getMonth() || (now.getMonth() === birthdate.getMonth() && now.getDate() < birthdate.getDate());
  if (beforeBirthday) {
    age -= 1;
  }
  return age;
}

export type BirthdateResult = { ok: true; iso: string } | { ok: false; error: string };

/** Validates day/month/year inputs and returns an ISO date (YYYY-MM-DD). */
export function parseBirthdate(day: string, month: string, year: string, now: Date = new Date()): BirthdateResult {
  const d = Number(day);
  const m = Number(month);
  const y = Number(year);
  if (!/^\d{1,2}$/.test(day) || !/^\d{1,2}$/.test(month) || !/^\d{4}$/.test(year)) {
    return { ok: false, error: "Enter your birthdate as DD / MM / YYYY." };
  }
  const date = new Date(y, m - 1, d);
  if (date.getFullYear() !== y || date.getMonth() !== m - 1 || date.getDate() !== d) {
    return { ok: false, error: "This date does not exist." };
  }
  const age = ageOn(date, now);
  if (age < MIN_AGE) {
    return { ok: false, error: "You must be at least 18 to use Lueur." };
  }
  if (age > MAX_AGE) {
    return { ok: false, error: "Please check the year." };
  }
  return { ok: true, iso: `${y}-${String(m).padStart(2, "0")}-${String(d).padStart(2, "0")}` };
}

export function splitIsoDate(iso: string | null): { day: string; month: string; year: string } {
  if (!iso) {
    return { day: "", month: "", year: "" };
  }
  const [year, month, day] = iso.split("-");
  return { day: day ?? "", month: month ?? "", year: year ?? "" };
}

export function isValidEmail(email: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim());
}

/** Mirrors the API password policy so users get instant feedback. */
export function passwordProblem(password: string): string | null {
  if (password.length < 8) {
    return "Use at least 8 characters.";
  }
  if (new TextEncoder().encode(password).length > 72) {
    return "Use at most 72 characters.";
  }
  if (!/[0-9]/.test(password) || !/[A-Za-z\u0080-\uFFFF]/.test(password)) {
    return "Mix letters and at least one digit.";
  }
  return null;
}
