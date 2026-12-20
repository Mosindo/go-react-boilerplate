import { apiRequest } from "./client";
import type { AuthResponse, Badges, Me } from "./types";

export function register(email: string, password: string): Promise<AuthResponse> {
  return apiRequest<AuthResponse>("/auth/register", {
    method: "POST",
    auth: false,
    body: { email, password, acceptTerms: true }
  });
}

export function login(email: string, password: string): Promise<AuthResponse> {
  return apiRequest<AuthResponse>("/auth/login", { method: "POST", auth: false, body: { email, password } });
}

export function logout(refreshToken: string): Promise<void> {
  return apiRequest("/auth/logout", { method: "POST", auth: false, body: { refreshToken } });
}

export function forgotPassword(email: string): Promise<void> {
  return apiRequest("/auth/password/forgot", { method: "POST", auth: false, body: { email } });
}

export function resetPassword(email: string, code: string, newPassword: string): Promise<void> {
  return apiRequest("/auth/password/reset", {
    method: "POST",
    auth: false,
    body: { email, code, newPassword }
  });
}

export function fetchMe(): Promise<Me> {
  return apiRequest<Me>("/me");
}

export function changePassword(currentPassword: string, newPassword: string): Promise<void> {
  return apiRequest("/me/password", { method: "PUT", body: { currentPassword, newPassword } });
}

export function deleteAccount(password: string): Promise<void> {
  return apiRequest("/me", { method: "DELETE", body: { password } });
}

export function fetchBadges(): Promise<Badges> {
  return apiRequest<Badges>("/me/badges");
}
