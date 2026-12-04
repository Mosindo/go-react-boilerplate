import { apiRequest } from "./client";
import type { AuthSession, AuthUser } from "./types";

export function register(email: string, password: string): Promise<AuthSession> {
  return apiRequest<AuthSession>("/auth/register", { method: "POST", body: { email, password }, auth: false });
}

export function login(email: string, password: string): Promise<AuthSession> {
  return apiRequest<AuthSession>("/auth/login", { method: "POST", body: { email, password }, auth: false });
}

export function refreshSession(refreshToken: string): Promise<AuthSession> {
  return apiRequest<AuthSession>("/auth/refresh", { method: "POST", body: { refreshToken }, auth: false });
}

export function logout(refreshToken: string): Promise<void> {
  return apiRequest("/auth/logout", { method: "POST", body: { refreshToken }, auth: false });
}

export function requestPasswordReset(email: string): Promise<void> {
  return apiRequest("/auth/password/forgot", { method: "POST", body: { email }, auth: false });
}

export function resetPassword(email: string, code: string, password: string): Promise<AuthSession> {
  return apiRequest<AuthSession>("/auth/password/reset", {
    method: "POST",
    body: { email, code, password },
    auth: false
  });
}

export function fetchMe(): Promise<AuthUser> {
  return apiRequest<AuthUser>("/me");
}

export function deleteAccount(password: string): Promise<void> {
  return apiRequest("/me", { method: "DELETE", body: { password } });
}
