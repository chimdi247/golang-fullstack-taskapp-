import { By, until, type WebDriver } from "selenium-webdriver";
import { APP_URL, PASSWORD, addTaskViaApi, buildDriver, registerViaApi, uniqueEmail } from "./driver";

let driver: WebDriver;

beforeAll(async () => {
	driver = await buildDriver();
});
afterAll(async () => {
	await driver?.quit();
});

const tid = (id: string) => By.css(`[data-testid="${id}"]`);
const waitFor = (id: string) => driver.wait(until.elementLocated(tid(id)), 15_000);
const type = async (id: string, text: string) => (await waitFor(id)).sendKeys(text);
const click = async (id: string) => (await waitFor(id)).click();

const login = async (email: string, password: string) => {
	await driver.get(`${APP_URL}/login`);
	await type("email", email);
	await type("password", password);
	await click("submit");
};

const logout = async () => {
	await click("logout");
	await driver.wait(until.urlContains("/login"), 10_000);
};

describe("registration and login (Selenium)", () => {
	it("registers through the form and lands on the task list", async () => {
		await driver.get(`${APP_URL}/register`);
		await type("name", "Selenium Jane");
		await type("email", uniqueEmail("reg"));
		await type("password", PASSWORD);
		await type("confirm", PASSWORD);
		await click("submit");

		await driver.wait(until.elementLocated(tid("user-name")), 15_000);
		expect(await (await waitFor("user-name")).getText()).toBe("Selenium Jane");
		expect(await driver.getCurrentUrl()).toBe(`${APP_URL}/`);
	});

	it("rejects a wrong password with a generic error", async () => {
		const u = await registerViaApi();
		await login(u.email, "WrongPass123");
		expect(await (await waitFor("form-error")).getText()).toContain("Invalid e-mail or password");
		expect(await driver.getCurrentUrl()).toContain("/login");
	});

	it("sends anonymous visitors to the login page", async () => {
		await driver.get(`${APP_URL}/`);
		await driver.executeScript("window.localStorage.clear()");
		await driver.get(`${APP_URL}/`);
		await driver.wait(until.urlContains("/login"), 10_000);
	});

	it("shows the forgot-password confirmation", async () => {
		await driver.get(`${APP_URL}/forgot-password`);
		await type("email", uniqueEmail("ghost"));
		await click("submit");
		expect(await (await waitFor("form-success")).getText()).toContain("If an account exists");
	});
});

describe("private tasks (Selenium)", () => {
	it("adds, completes and deletes a task", async () => {
		const u = await registerViaApi();
		await login(u.email, u.password);

		await type("todo-input", "Selenium task");
		await click("todo-add");
		await driver.wait(until.elementLocated(tid("todo-item")), 10_000);
		expect(await (await waitFor("todo-body")).getText()).toBe("Selenium task");

		await click("todo-complete");
		await driver.wait(until.elementTextContains(await waitFor("todo-item"), "Done"), 10_000);

		await click("todo-delete");
		await driver.wait(until.elementLocated(tid("todos-empty")), 10_000);
		await logout();
	});

	it("each user only sees their own tasks in the same browser", async () => {
		const alice = await registerViaApi("Alice");
		const bob = await registerViaApi("Bob");
		await addTaskViaApi(alice.token, "alice: private");
		await addTaskViaApi(bob.token, "bob: private");

		await login(alice.email, alice.password);
		await driver.wait(until.elementLocated(tid("todo-item")), 10_000);
		let bodies = await Promise.all((await driver.findElements(tid("todo-body"))).map((e) => e.getText()));
		expect(bodies).toEqual(["alice: private"]);
		await logout();

		await login(bob.email, bob.password);
		await driver.wait(until.elementLocated(tid("todo-item")), 10_000);
		bodies = await Promise.all((await driver.findElements(tid("todo-body"))).map((e) => e.getText()));
		expect(bodies).toEqual(["bob: private"]);
		await logout();
	});
});
