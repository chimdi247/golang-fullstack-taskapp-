import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// In dev the API is reached through the Vite proxy (same origin, exactly like nginx does in docker):
//   VITE_DEV_API_TARGET=http://localhost:5000 npm run dev
const apiTarget = process.env.VITE_DEV_API_TARGET ?? "http://localhost:5000";

// https://vitejs.dev/config/
export default defineConfig({
	plugins: [react()],
	server: {
		port: 5173,
		proxy: {
			"/api": { target: apiTarget, changeOrigin: true },
		},
	},
});
