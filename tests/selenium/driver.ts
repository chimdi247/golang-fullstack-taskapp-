import { Builder, type WebDriver } from "selenium-webdriver";
import chrome from "selenium-webdriver/chrome";

export const APP_URL = process.env.APP_URL ?? "http://localhost";
export const API_URL = process.env.API_URL ?? "http://localhost/api";
export const MAILHOG_URL = process.env.MAILHOG_URL ?? "http://localhost:8025";

export const PASSWORD = "Passw0rd123";

/**
 * Local Chrome (driver managed by Selenium Manager), or a Selenium Grid / standalone container:
 *   docker compose -f docker-compose.yml -f tests/docker-compose.tests.yml --profile mailhog --profile selenium up -d
 *   SELENIUM_REMOTE_URL=http://localhost:4444/wd/hub APP_URL=http://frontend API_URL=http://frontend/api \
 *   MAILHOG_URL=http://localhost:8025 npm run test:selenium
 * (a browser inside the compose network reaches the app as http://frontend)
 */
export async function buildDriver(): Promise<WebDriver> {
	const options = new chrome.Options().addArguments("--headless=new", "--no-sandbox", "--disable-dev-shm-usage", "--window-size=1280,900");
	const builder = new Builder().forBrowser("chrome").setChromeOptions(options);
	if (process.env.SELENIUM_REMOTE_URL) builder.usingServer(process.env.SELENIUM_REMOTE_URL);
	return builder.build();
}

const rand = () => `${Date.now().toString(36)}${Math.floor(Math.random() * 1e9).toString(36)}`;
export const uniqueEmail = (prefix = "sel") => `${prefix}-${rand()}@example.com`;

export async function registerViaApi(name = "Selenium User") {
	const email = uniqueEmail();
	const res = await fetch(`${API_URL}/auth/register`, {
		method: "POST",
		headers: { "content-type": "application/json" },
		body: JSON.stringify({ name, email, password: PASSWORD }),
	});
	if (res.status !== 201) throw new Error(`register failed: ${res.status} ${await res.text()}`);
	const body = (await res.json()) as { token: string };
	return { name, email, password: PASSWORD, token: body.token };
}

export async function addTaskViaApi(token: string, body: string) {
	const res = await fetch(`${API_URL}/todos`, {
		method: "POST",
		headers: { "content-type": "application/json", authorization: `Bearer ${token}` },
		body: JSON.stringify({ body }),
	});
	if (res.status !== 201) throw new Error(`add task failed: ${res.status}`);
}
