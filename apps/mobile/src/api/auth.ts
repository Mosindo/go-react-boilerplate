import { apiRequest, jsonBody } from "./client";
import type { AuthResponse, ForgotPasswordResponse, Me } from "./types";

export function register(email: string, password: string): Promise<AuthResponse> {
  return apiRequest<AuthResponse>("/auth/register", {
    method: "POST",
    anonymous: true,
    body: jsonBody({ email, password })
  });
}

export function login(email: string, password: string): Promise<AuthResponse> {
  return apiRequest<AuthResponse>("/auth/login", {
    method: "POST",
    anonymous: true,
    body: jsonBody({ email, password })
  });
}

export function logout(refreshToken: string): Promise<void> {
  return apiRequest("/auth/logout", { method: "POST", anonymous: true, body: jsonBody({ refreshToken }) });
}

export function requestPasswordReset(email: string): Promise<ForgotPasswordResponse> {
  return apiRequest<ForgotPasswordResponse>("/auth/password/forgot", {
    method: "POST",
    anonymous: true,
    body: jsonBody({ email })
  });
}

export function resetPassword(email: string, code: string, password: string): Promise<void> {
  return apiRequest("/auth/password/reset", {
    method: "POST",
    anonymous: true,
    body: jsonBody({ email, code, password })
  });
}

export function fetchMe(): Promise<Me> {
  return apiRequest<Me>("/me");
}

export function deleteAccount(password: string): Promise<void> {
  return apiRequest("/me", { method: "DELETE", body: jsonBody({ password }) });
}
