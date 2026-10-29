/// <reference types="cypress" />

export const PASSWORD = "Passw0rd123";

export interface TestUser {
	name: string;
	email: string;
	password: string;
	token?: string;
}

declare global {
	namespace Cypress {
		interface Chainable {
			/** creates an account through the API (and yields it with its JWT) */
			registerViaApi(name?: string): Chainable<TestUser>;
			/** signs in through the login form */
			loginViaUi(user: Pick<TestUser, "email" | "password">): Chainable<void>;
			/** creates tasks through the API for an existing user */
			addTasksViaApi(user: TestUser, ...bodies: string[]): Chainable<void>;
			/** polls MailHog until an e-mail for `to` with `subject` arrives; yields its raw body */
			mailFor(to: string, subject: string): Chainable<string>;
		}
	}
}

const rand = () => `${Date.now().toString(36)}${Math.floor(Math.random() * 1e9).toString(36)}`;
export const uniqueEmail = (prefix = "cy") => `${prefix}-${rand()}@example.com`;

Cypress.Commands.add("registerViaApi", (name = "Cypress User") => {
	const user: TestUser = { name, email: uniqueEmail(), password: PASSWORD };
	return cy
		.request("POST", `${Cypress.env("apiUrl")}/auth/register`, user)
		.then((res) => {
			expect(res.status).to.eq(201);
			return { ...user, token: res.body.token as string };
		});
});

Cypress.Commands.add("loginViaUi", ({ email, password }) => {
	cy.visit("/login");
	cy.get('[data-testid="email"]').type(email);
	cy.get('[data-testid="password"]').type(password, { log: false });
	cy.get('[data-testid="submit"]').click();
});

Cypress.Commands.add("addTasksViaApi", (user, ...bodies) => {
	bodies.forEach((body) => {
		cy.request({
			method: "POST",
			url: `${Cypress.env("apiUrl")}/todos`,
			headers: { Authorization: `Bearer ${user.token}` },
			body: { body },
		});
	});
});

Cypress.Commands.add("mailFor", (to, subject) => {
	const attempt = (tries: number): Cypress.Chainable<string> =>
		cy
			.request(`${Cypress.env("mailhogUrl")}/api/v2/search?kind=to&query=${encodeURIComponent(to)}`)
			.then((res) => {
				const hit = (res.body.items ?? []).find((i: any) => String(i.Content?.Headers?.Subject?.[0] ?? "").includes(subject));
				if (hit) return cy.wrap(String(hit.Content.Body));
				if (tries <= 0) throw new Error(`no "${subject}" e-mail for ${to} in MailHog`);
				cy.wait(500);
				return attempt(tries - 1);
			});
	return attempt(40);
});

export {};
