import { api } from "./client";
import { setSession } from "./session";
import type { AuthResponse, AuthUser } from "./types";

async function persist(response: AuthResponse): Promise<AuthUser> {
  await setSession({ accessToken: response.accessToken, refreshToken: response.refreshToken });
  return response.user;
}

export async function register(email: string, password: string): Promise<AuthUser> {
  return persist(await api<AuthResponse>("/auth/register", { method: "POST", body: { email, password }, auth: false }));
}

export async function login(email: string, password: string): Promise<AuthUser> {
  return persist(await api<AuthResponse>("/auth/login", { method: "POST", body: { email, password }, auth: false }));
}

export async function logout(refreshToken: string): Promise<void> {
  await api("/auth/logout", { method: "POST", body: { refreshToken }, auth: false });
}

export function me(): Promise<AuthUser> {
  return api<AuthUser>("/me");
}

export function requestPasswordReset(email: string): Promise<void> {
  return api("/auth/password/forgot", { method: "POST", body: { email }, auth: false });
}

export function resetPassword(email: string, code: string, newPassword: string): Promise<void> {
  return api("/auth/password/reset", { method: "POST", body: { email, code, newPassword }, auth: false });
}

export function deleteAccount(password: string): Promise<void> {
  return api("/me", { method: "DELETE", body: { password } });
}
