const AUTH_URL = process.env.NEXT_PUBLIC_AUTH_API_URL || "http://localhost:8081";
const WALLET_URL = process.env.NEXT_PUBLIC_WALLET_API_URL || "http://localhost:8082";

export interface User {
  id: number;
  name: string;
  email: string;
  created_at: string;
}

export interface Wallet {
  id: number;
  user_id: number;
  balance: number;
  created_at: string;
  updated_at: string;
}

export interface Transaction {
  id: number;
  type: "TOPUP" | "TRANSFER";
  from_user_id?: number;
  to_user_id: number;
  amount: number;
  created_at: string;
}

export interface TransactionsResponse {
  total_data: number;
  total_pages: number;
  limit: number;
  page: number;
  has_next: boolean;
  has_prev: boolean;
  filter_type: string;
  transactions: Transaction[];
}

export function getToken(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem("payflow_token");
}

export function setToken(token: string) {
  localStorage.setItem("payflow_token", token);
}

export function removeToken() {
  localStorage.removeItem("payflow_token");
}

async function request<T>(baseUrl: string, path: string, options: RequestInit = {}): Promise<T> {
  const token = getToken();
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(options.headers as Record<string, string>),
  };

  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }

  const res = await fetch(`${baseUrl}${path}`, {
    ...options,
    headers,
  });

  const data = await res.json().catch(() => ({}));

  if (!res.ok) {
    throw new Error(data.error || `Request failed with status ${res.status}`);
  }

  return data as T;
}

// Auth Service
export const authApi = {
  register: (payload: { name: string; email: string; password: string }) =>
    request<{ message: string; user: User }>(AUTH_URL, "/register", {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  login: (payload: { email: string; password: string }) =>
    request<{ token: string; user: User }>(AUTH_URL, "/login", {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  me: () => request<{ user: User }>(AUTH_URL, "/me"),
};

// Wallet Service
export const walletApi = {
  getWallet: () => request<{ wallet: Wallet }>(WALLET_URL, "/wallet"),

  topUp: (amount: number) =>
    request<{ message: string; balance: number }>(WALLET_URL, "/wallet/topup", {
      method: "POST",
      body: JSON.stringify({ amount }),
    }),

  transfer: (to_user_id: number, amount: number) =>
    request<{ message: string; amount: number }>(WALLET_URL, "/wallet/transfer", {
      method: "POST",
      body: JSON.stringify({ to_user_id, amount }),
    }),

  getTransactions: (params: { page?: number; limit?: number; type?: string }) => {
    const query = new URLSearchParams();
    if (params.page) query.set("page", String(params.page));
    if (params.limit) query.set("limit", String(params.limit));
    if (params.type) query.set("type", params.type);
    return request<TransactionsResponse>(WALLET_URL, `/wallet/transactions?${query.toString()}`);
  },
};