import { api, registerAndLogin } from "./helpers";

const add = async (token: string, body: string) => {
	const res = await api("POST", "/todos", { token, body: { body } });
	expect(res.status).toBe(201);
	return res.body._id as string;
};

describe("tasks require authentication", () => {
	it("every task route answers 401 without a valid token", async () => {
		const u = await registerAndLogin("auth");
		const id = await add(u.token, "x");
		for (const [method, path] of [
			["GET", "/todos"],
			["POST", "/todos"],
			["PATCH", `/todos/${id}`],
			["DELETE", `/todos/${id}`],
		] as const) {
			expect((await api(method, path, { body: { body: "x" } })).status, `${method} ${path}`).toBe(401);
			expect((await api(method, path, { token: "garbage", body: { body: "x" } })).status, `${method} ${path}`).toBe(401);
		}
	});
});

describe("each user only sees and changes their own tasks", () => {
	it("lists only the caller's tasks", async () => {
		const alice = await registerAndLogin("alice");
		const bob = await registerAndLogin("bob");
		await add(alice.token, "alice: buy milk");
		await add(alice.token, "alice: call mom");
		await add(bob.token, "bob: write report");

		const a = (await api("GET", "/todos", { token: alice.token })).body as any[];
		const b = (await api("GET", "/todos", { token: bob.token })).body as any[];
		expect(a.map((t) => t.body).sort()).toEqual(["alice: buy milk", "alice: call mom"]);
		expect(b.map((t) => t.body)).toEqual(["bob: write report"]);
		expect(a[0].userId).toBeUndefined(); // owner id is not exposed
	});

	it("a new user starts with an empty list ([] not null)", async () => {
		const u = await registerAndLogin("empty");
		const res = await api("GET", "/todos", { token: u.token });
		expect(res.status).toBe(200);
		expect(res.body).toEqual([]);
	});

	it("other users get 404 when they try to complete or delete someone else's task - and nothing changes", async () => {
		const alice = await registerAndLogin("alice2");
		const bob = await registerAndLogin("bob2");
		const id = await add(alice.token, "private");

		expect((await api("PATCH", `/todos/${id}`, { token: bob.token })).status).toBe(404);
		expect((await api("DELETE", `/todos/${id}`, { token: bob.token })).status).toBe(404);

		const list = (await api("GET", "/todos", { token: alice.token })).body as any[];
		expect(list).toHaveLength(1);
		expect(list[0].completed).toBe(false);
	});

	it("the owner cannot be chosen through the request body", async () => {
		const alice = await registerAndLogin("alice3");
		const bob = await registerAndLogin("bob3");
		await api("POST", "/todos", { token: bob.token, body: { body: "planted", userId: alice.id, user_id: alice.id } });
		expect((await api("GET", "/todos", { token: alice.token })).body).toEqual([]);
	});

	it("a brand new account never sees another account's tasks", async () => {
		const u = await registerAndLogin("reset-scope");
		await add(u.token, "mine");
		const other = await registerAndLogin("other");
		expect((await api("GET", "/todos", { token: other.token })).body).toEqual([]);
	});
});

describe("task lifecycle and validation", () => {
	it("create -> complete -> delete", async () => {
		const u = await registerAndLogin("life");
		const id = await add(u.token, "  write tests  ");

		let list = (await api("GET", "/todos", { token: u.token })).body as any[];
		expect(list).toMatchObject([{ _id: id, body: "write tests", completed: false }]);

		expect((await api("PATCH", `/todos/${id}`, { token: u.token })).status).toBe(200);
		list = (await api("GET", "/todos", { token: u.token })).body as any[];
		expect(list[0].completed).toBe(true);

		expect((await api("DELETE", `/todos/${id}`, { token: u.token })).status).toBe(200);
		expect((await api("GET", "/todos", { token: u.token })).body).toEqual([]);
		expect((await api("DELETE", `/todos/${id}`, { token: u.token })).status).toBe(404);
	});

	it("validates the body and the id", async () => {
		const u = await registerAndLogin("valid");
		expect((await api("POST", "/todos", { token: u.token, body: { body: "   " } })).status).toBe(400);
		expect((await api("POST", "/todos", { token: u.token, body: { body: "x".repeat(501) } })).status).toBe(400);
		expect((await api("POST", "/todos", { token: u.token, rawBody: "{broken" })).status).toBe(400);
		expect((await api("PATCH", "/todos/not-an-id", { token: u.token })).status).toBe(400);
		expect((await api("DELETE", "/todos/64b7f0f0f0f0f0f0f0f0f0f0", { token: u.token })).status).toBe(404);
	});
});
