"use server";

import { setCookie, getCookie, deleteCookie } from "@/lib/utils/server-utils";
import { redirect } from "next/navigation";
import { apiClient } from "@/lib/api";
import { PATH } from "../constants/path";

interface AuthResponse {
  access_token: string;
  refresh_token: string;
  access_token_expires_at: string;
  refresh_token_expires_at: string;
  user: {
    id: number;
    email: string;
    name?: string | null;
    created_at: string;
    updated_at: string;
  };
}

export async function loginAction(data: { email: string; password: string }) {
  const response = await apiClient.post<AuthResponse>("/api/auth/login", data);
  // Set cookies
  await setCookie("accessToken", response.access_token, {
    expires: new Date(response.access_token_expires_at),
    httpOnly: true,
  });
  await setCookie("refreshToken", response.refresh_token, {
    expires: new Date(response.refresh_token_expires_at),
    httpOnly: true,
  });

  redirect(PATH.HOME);
}

export async function registerAction(data: {
  email: string;
  password: string;
  name?: string;
}) {
  const response = await apiClient.post<AuthResponse>("/api/auth/register", {
    email: data.email,
    password: data.password,
    ...(data.name ? { name: data.name } : {}),
  });

  // Set cookies
  await setCookie("accessToken", response.access_token, {
    expires: new Date(response.access_token_expires_at),
    httpOnly: true,
  });
  await setCookie("refreshToken", response.refresh_token, {
    expires: new Date(response.refresh_token_expires_at),
    httpOnly: true,
  });

  // Redirect to home
  redirect(PATH.HOME);
}

export async function logoutAction() {
  const refreshToken = await getCookie("refreshToken");

  if (refreshToken) {
    await apiClient.post("/api/auth/logout", {
      refresh_token: refreshToken,
    });
  }

  // Clear cookies
  await deleteCookie("accessToken");
  await deleteCookie("refreshToken");

  redirect(PATH.LOGIN);
}
