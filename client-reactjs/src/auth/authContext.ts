import { createContext } from "react";
import type { User } from "../api";

export interface AuthState {
	user: User | null;
	/** true while a stored token is being verified on page load */
	loading: boolean;
	login: (email: string, password: string) => Promise<void>;
	register: (name: string, email: string, password: string) => Promise<void>;
	logout: () => void;
}

export const AuthContext = createContext<AuthState | null>(null);
