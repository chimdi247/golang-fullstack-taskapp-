import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { api, ApiError, setUnauthorizedHandler, tokenStore } from "../../../client-reactjs/src/api";

const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

describe("api client", () => {
	const fetchMock = vi.fn();

	beforeEach(() => {
		localStorage.clear();
		fetchMock.mockReset();
		vi.stubGlobal("fetch", fetchMock);
	});
	afterEach(() => {
		setUnauthorizedHandler(null);
		vi.unstubAllGlobals();
	});

	it("sends the JWT as a Bearer token", async () => {
		tokenStore.set("my.jwt.token");
		fetchMock.mockResolvedValue(json(200, [{ _id: "1" }]));

		const data = await api<unknown[]>("/todos");

		expect(data).toEqual([{ _id: "1" }]);
		const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
		expect(url).toBe("/api/todos");
		expect((init.headers as Record<string, string>).Authorization).toBe("Bearer my.jwt.token");
	});

	it("does not send the token to public endpoints", async () => {
		tokenStore.set("my.jwt.token");
		fetchMock.mockResolvedValue(json(200, {}));

		await api("/auth/login", { method: "POST", body: { email: "a@b.com", password: "x" }, auth: false });

		const init = fetchMock.mock.calls[0]![1] as RequestInit;
		expect((init.headers as Record<string, string>).Authorization).toBeUndefined();
		expect((init.headers as Record<string, string>)["Content-Type"]).toBe("application/json");
		expect(init.body).toBe(JSON.stringify({ email: "a@b.com", password: "x" }));
	});

	it("throws an ApiError carrying the server's message and status", async () => {
		fetchMock.mockResolvedValue(json(409, { error: "An account with this e-mail address already exists" }));

		await expect(api("/auth/register", { method: "POST", body: {}, auth: false })).rejects.toMatchObject({
			name: "ApiError",
			status: 409,
			message: "An account with this e-mail address already exists",
		});
	});

	it("signs the user out (handler) on a 401 for authenticated calls only", async () => {
		const onUnauthorized = vi.fn();
		setUnauthorizedHandler(onUnauthorized);
		fetchMock.mockResolvedValue(json(401, { error: "Authentication required" }));

		await expect(api("/todos")).rejects.toBeInstanceOf(ApiError);
		expect(onUnauthorized).toHaveBeenCalledTimes(1);

		// a failed LOGIN is a 401 as well, but must not trigger a sign-out loop
		await expect(api("/auth/login", { method: "POST", body: {}, auth: false })).rejects.toBeInstanceOf(ApiError);
		expect(onUnauthorized).toHaveBeenCalledTimes(1);
	});

	it("reports an unreachable server with status 0", async () => {
		fetchMock.mockRejectedValue(new TypeError("Failed to fetch"));
		await expect(api("/todos")).rejects.toMatchObject({ status: 0, message: expect.stringContaining("Cannot reach the server") });
	});

	it("falls back to a generic message when the error body is not JSON", async () => {
		fetchMock.mockResolvedValue(new Response("<html>Bad gateway</html>", { status: 502 }));
		await expect(api("/todos")).rejects.toMatchObject({ status: 502, message: "Request failed (502)" });
	});

	it("handles empty successful responses", async () => {
		fetchMock.mockResolvedValue(new Response(null, { status: 200 }));
		await expect(api("/health")).resolves.toBeNull();
	});
});

describe("tokenStore", () => {
	beforeEach(() => localStorage.clear());

	it("stores, reads and clears the token", () => {
		expect(tokenStore.get()).toBeNull();
		tokenStore.set("abc");
		expect(tokenStore.get()).toBe("abc");
		tokenStore.clear();
		expect(tokenStore.get()).toBeNull();
	});
});
