import { useQueryClient } from "@tanstack/react-query";
import { ReactNode, useCallback, useEffect, useMemo, useState } from "react";
import { api, AuthResponse, setUnauthorizedHandler, tokenStore, User } from "../api";
import { AuthContext, AuthState } from "./authContext";

export default function AuthProvider({ children }: { children: ReactNode }) {
	const queryClient = useQueryClient();
	const [user, setUser] = useState<User | null>(null);
	const [loading, setLoading] = useState<boolean>(() => tokenStore.get() !== null);

	const logout = useCallback(() => {
		tokenStore.clear();
		setUser(null);
		queryClient.clear(); // never keep one user's tasks in the cache for the next user
	}, [queryClient]);

	// any 401 from the API (expired or revoked JWT) signs the user out
	useEffect(() => {
		setUnauthorizedHandler(logout);
		return () => setUnauthorizedHandler(null);
	}, [logout]);

	// restore the session after a page reload
	useEffect(() => {
		if (!tokenStore.get()) return;
		api<{ user: User }>("/auth/me")
			.then((res) => setUser(res.user))
			.catch(() => tokenStore.clear())
			.finally(() => setLoading(false));
	}, []);

	const login = useCallback(async (email: string, password: string) => {
		const res = await api<AuthResponse>("/auth/login", { method: "POST", body: { email, password }, auth: false });
		tokenStore.set(res.token);
		setUser(res.user);
	}, []);

	const register = useCallback(async (name: string, email: string, password: string) => {
		const res = await api<AuthResponse>("/auth/register", { method: "POST", body: { name, email, password }, auth: false });
		tokenStore.set(res.token);
		setUser(res.user);
	}, []);

	const value = useMemo<AuthState>(() => ({ user, loading, login, register, logout }), [user, loading, login, register, logout]);

	return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}
