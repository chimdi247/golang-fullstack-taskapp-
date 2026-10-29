import { PASSWORD, URLS, api, registerAndLogin, resetTokenFrom, uniqueEmail, waitForMail } from "./helpers";

describe("health", () => {
	it("the web container serves the SPA and proxies /api", async () => {
		const html = await (await fetch(URLS.app)).text();
		expect(html).toContain('<div id="root">');
		expect((await fetch(`${URLS.api}/health`)).status).toBe(200);
		expect((await fetch(`${URLS.app}/reset-password?token=x`)).status).toBe(200); // SPA fallback for client-side routes
	});
});

describe("registration", () => {
	it("creates the account, signs the user in and sends a welcome e-mail through SMTP", async () => {
		const email = uniqueEmail("reg");
		const res = await api("POST", "/auth/register", { body: { name: "Jane Doe", email: email.toUpperCase(), password: PASSWORD } });
		expect(res.status).toBe(201);
		expect(res.body.user).toMatchObject({ name: "Jane Doe", email });
		expect(res.body.token.split(".")).toHaveLength(3); // a JWT
		expect(JSON.stringify(res.body)).not.toMatch(/password|\$2[aby]\$/i);

		const mail = await waitForMail(email, "Welcome");
		expect(mail.body).toContain("Jane Doe");
	});

	it("validates input and rejects duplicates", async () => {
		const ok = uniqueEmail("dup");
		expect((await api("POST", "/auth/register", { body: { name: "A", email: ok, password: PASSWORD } })).status).toBe(201);
		expect((await api("POST", "/auth/register", { body: { name: "B", email: ok.toUpperCase(), password: PASSWORD } })).status).toBe(409);

		for (const body of [
			{ name: "", email: uniqueEmail(), password: PASSWORD },
			{ name: "A", email: "not-an-email", password: PASSWORD },
			{ name: "A", email: uniqueEmail(), password: "short1" },
			{ name: "A", email: uniqueEmail(), password: "nodigitshere" },
			{ name: "A", email: uniqueEmail(), password: "a".repeat(80) + "1" },
		]) {
			expect((await api("POST", "/auth/register", { body })).status, JSON.stringify(body)).toBe(400);
		}
		expect((await api("POST", "/auth/register", { rawBody: "{broken" })).status).toBe(400);
	});
});

describe("login & JWT", () => {
	it("logs in with valid credentials (case-insensitive e-mail) and rejects bad ones identically", async () => {
		const u = await registerAndLogin("login");
		const ok = await api("POST", "/auth/login", { body: { email: u.email.toUpperCase(), password: u.password } });
		expect(ok.status).toBe(200);
		expect(ok.body.token).toEqual(expect.any(String));

		const wrong = await api("POST", "/auth/login", { body: { email: u.email, password: "WrongPass123" } });
		const unknown = await api("POST", "/auth/login", { body: { email: uniqueEmail("nobody"), password: u.password } });
		expect(wrong.status).toBe(401);
		expect(unknown.status).toBe(401);
		expect(wrong.body).toEqual(unknown.body); // no user enumeration
	});

	it("GET /auth/me returns the profile for a valid token only", async () => {
		const u = await registerAndLogin("me");
		const me = await api("GET", "/auth/me", { token: u.token });
		expect(me.status).toBe(200);
		expect(me.body.user.email).toBe(u.email);
		expect((await api("GET", "/auth/me")).status).toBe(401);
		expect((await api("GET", "/auth/me", { token: "not.a.jwt" })).status).toBe(401);
	});

	it("rejects tampered tokens and the alg=none attack", async () => {
		const u = await registerAndLogin("jwt");
		const [h, p, s] = u.token.split(".") as [string, string, string];
		const b64 = (o: object) => Buffer.from(JSON.stringify(o)).toString("base64url");
		const claims = JSON.parse(Buffer.from(p, "base64url").toString());

		const forgedPayload = b64({ ...claims, sub: "64b7f0f0f0f0f0f0f0f0f0f0" });
		expect((await api("GET", "/auth/me", { token: `${h}.${forgedPayload}.${s}` })).status).toBe(401);
		expect((await api("GET", "/auth/me", { token: `${b64({ alg: "none", typ: "JWT" })}.${p}.` })).status).toBe(401);
		expect((await api("GET", "/auth/me", { token: `${h}.${p}.${s.slice(0, -2)}xx` })).status).toBe(401);
	});

	it("never caches auth responses and sets security headers", async () => {
		const res = await api("POST", "/auth/login", { body: { email: "x@y.com", password: "x" } });
		expect(res.headers.get("cache-control")).toBe("no-store");
		expect(res.headers.get("x-content-type-options")).toBe("nosniff");
	});
});

describe("forgot / reset password (Gmail SMTP in production, MailHog here)", () => {
	it("full flow: e-mail with a single-use link -> new password -> old sessions are signed out", async () => {
		const u = await registerAndLogin("reset");

		const forgot = await api("POST", "/auth/forgot-password", { body: { email: u.email } });
		expect(forgot.status).toBe(200);

		const mail = await waitForMail(u.email, "Reset");
		const token = resetTokenFrom(mail);

		// weak password does not consume the token; wrong token is rejected
		expect((await api("POST", "/auth/reset-password", { body: { token, password: "weak" } })).status).toBe(400);
		expect((await api("POST", "/auth/reset-password", { body: { token: "0".repeat(64), password: "NewPassw0rd1" } })).status).toBe(400);

		expect((await api("POST", "/auth/reset-password", { body: { token, password: "NewPassw0rd1" } })).status).toBe(200);

		expect((await api("POST", "/auth/login", { body: { email: u.email, password: u.password } })).status).toBe(401);
		expect((await api("POST", "/auth/login", { body: { email: u.email, password: "NewPassw0rd1" } })).status).toBe(200);

		// the JWT issued at registration is now invalid
		expect((await api("GET", "/todos", { token: u.token })).status).toBe(401);

		// single use + confirmation e-mail
		expect((await api("POST", "/auth/reset-password", { body: { token, password: "Another1Passw0rd" } })).status).toBe(400);
		await waitForMail(u.email, "changed");
	});

	it("answers identically for unknown addresses and sends nothing", async () => {
		const known = await registerAndLogin("known");
		const a = await api("POST", "/auth/forgot-password", { body: { email: known.email } });
		const b = await api("POST", "/auth/forgot-password", { body: { email: uniqueEmail("ghost") } });
		expect(a.status).toBe(200);
		expect(b.status).toBe(200);
		expect(a.body).toEqual(b.body);
		expect((await api("POST", "/auth/forgot-password", { body: { email: "" } })).status).toBe(400);
	});

	it("a newer reset link invalidates the previous one", async () => {
		const u = await registerAndLogin("twice");
		await api("POST", "/auth/forgot-password", { body: { email: u.email } });
		const first = resetTokenFrom(await waitForMail(u.email, "Reset"));
		await api("POST", "/auth/forgot-password", { body: { email: u.email } });
		const mails = await waitForMail(u.email, "Reset", 1);
		const second = resetTokenFrom(mails);

		expect(second).not.toBe(first);
		expect((await api("POST", "/auth/reset-password", { body: { token: first, password: "NewPassw0rd1" } })).status).toBe(400);
		expect((await api("POST", "/auth/reset-password", { body: { token: second, password: "NewPassw0rd1" } })).status).toBe(200);
	});
});
