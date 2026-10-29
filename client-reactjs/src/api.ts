export const BASE_URL: string = import.meta.env.VITE_API_URL || "/api";

const TOKEN_KEY = "taskapp.token";

/** The JWT lives in localStorage: simple for a SPA, but readable by any script on the page - keep the CSP tight. */
export const tokenStore = {
	get: (): string | null => localStorage.getItem(TOKEN_KEY),
	set: (token: string) => localStorage.setItem(TOKEN_KEY, token),
	clear: () => localStorage.removeItem(TOKEN_KEY),
};

export class ApiError extends Error {
	status: number;
	constructor(message: string, status: number) {
		super(message);
		this.name = "ApiError";
		this.status = status;
	}
}

let onUnauthorized: (() => void) | null = null;

/** Called when the server answers 401 to an authenticated request (expired / revoked token). */
export const setUnauthorizedHandler = (handler: (() => void) | null) => {
	onUnauthorized = handler;
};

interface RequestOptions {
	method?: string;
	body?: unknown;
	/** false for public endpoints (login, register, ...): no Authorization header, no automatic sign-out on 401 */
	auth?: boolean;
}

export async function api<T = unknown>(path: string, options: RequestOptions = {}): Promise<T> {
	const { method = "GET", body, auth = true } = options;

	const headers: Record<string, string> = {};
	if (body !== undefined) headers["Content-Type"] = "application/json";
	const token = tokenStore.get();
	if (auth && token) headers["Authorization"] = `Bearer ${token}`;

	let res: Response;
	try {
		res = await fetch(BASE_URL + path, {
			method,
			headers,
			body: body !== undefined ? JSON.stringify(body) : undefined,
		});
	} catch {
		throw new ApiError("Cannot reach the server. Please check your connection and try again.", 0);
	}

	const text = await res.text();
	let data: unknown = null;
	if (text) {
		try {
			data = JSON.parse(text);
		} catch {
			data = null;
		}
	}

	if (!res.ok) {
		const message = (data as { error?: string } | null)?.error ?? `Request failed (${res.status})`;
		if (res.status === 401 && auth && onUnauthorized) onUnauthorized();
		throw new ApiError(message, res.status);
	}
	return data as T;
}

export interface User {
	id: string;
	name: string;
	email: string;
	createdAt: string;
}

export interface AuthResponse {
	token: string;
	expiresAt: string;
	user: User;
}
