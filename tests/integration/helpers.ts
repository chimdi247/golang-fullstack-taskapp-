// Helpers for tests that run against the LIVE docker compose stack (see tests/docker-compose.tests.yml).
export const URLS = {
	app: process.env.APP_URL ?? "http://localhost",
	api: process.env.API_URL ?? "http://localhost/api",
	apiDirect: process.env.API_DIRECT_URL ?? "http://localhost:5000",
	mailhog: process.env.MAILHOG_URL ?? "http://localhost:8025",
};

export const PASSWORD = "Passw0rd123";

const rand = () => `${Date.now().toString(36)}${Math.floor(Math.random() * 1e9).toString(36)}`;
export const uniqueEmail = (prefix = "it") => `${prefix}-${rand()}@example.com`;

export interface Res<T = any> {
	status: number;
	body: T;
	headers: Headers;
}

export async function api<T = any>(method: string, path: string, opts: { token?: string; body?: unknown; rawBody?: string } = {}): Promise<Res<T>> {
	const res = await fetch(`${URLS.api}${path}`, {
		method,
		headers: {
			...(opts.body !== undefined || opts.rawBody !== undefined ? { "content-type": "application/json" } : {}),
			...(opts.token ? { authorization: `Bearer ${opts.token}` } : {}),
		},
		body: opts.rawBody ?? (opts.body === undefined ? undefined : JSON.stringify(opts.body)),
	});
	const text = await res.text();
	let body: any = text;
	try {
		body = text ? JSON.parse(text) : undefined;
	} catch {
		/* not JSON */
	}
	return { status: res.status, body, headers: res.headers };
}

export async function registerAndLogin(prefix = "it") {
	const email = uniqueEmail(prefix);
	const reg = await api("POST", "/auth/register", { body: { name: `User ${prefix}`, email, password: PASSWORD } });
	if (reg.status !== 201) throw new Error(`register failed: ${reg.status} ${JSON.stringify(reg.body)}`);
	return { email, password: PASSWORD, token: reg.body.token as string, id: reg.body.user.id as string };
}

/** Polls `fn` until it returns a truthy value (or throws on timeout). */
export async function eventually<T>(fn: () => Promise<T | undefined | null | false>, { timeoutMs = 30_000, intervalMs = 500, what = "condition" } = {}): Promise<T> {
	const deadline = Date.now() + timeoutMs;
	let last: unknown;
	while (Date.now() < deadline) {
		try {
			const v = await fn();
			if (v) return v;
		} catch (e) {
			last = e;
		}
		await new Promise((r) => setTimeout(r, intervalMs));
	}
	throw new Error(`timed out waiting for ${what}${last ? `: ${String(last)}` : ""}`);
}

export interface MailItem {
	subject: string;
	body: string;
	to: string;
}

/** Waits for an e-mail to `to` (optionally with a subject fragment) in MailHog and returns it. */
export async function waitForMail(to: string, subjectContains = "", afterCount = 0): Promise<MailItem> {
	return eventually(async () => {
		const r = await fetch(`${URLS.mailhog}/api/v2/search?kind=to&query=${encodeURIComponent(to)}&limit=50`);
		const j = await r.json();
		const items: MailItem[] = (j.items ?? []).map((i: any) => ({
			subject: String(i.Content?.Headers?.Subject?.[0] ?? ""),
			body: String(i.Content?.Body ?? ""),
			to,
		}));
		const matching = items.filter((m) => m.subject.includes(subjectContains));
		return matching.length > afterCount ? matching[0] : undefined; // MailHog returns newest first
	}, { what: `e-mail "${subjectContains}" for ${to}` });
}

export const resetTokenFrom = (mail: MailItem): string => {
	const m = mail.body.match(/reset-password\?token=([0-9a-f]{64})/);
	if (!m) throw new Error(`no reset token in e-mail:\n${mail.body}`);
	return m[1] as string;
};
