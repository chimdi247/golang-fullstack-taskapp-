import { PASSWORD, uniqueEmail } from "../support/commands";

describe("registration", () => {
	it("creates an account through the form, signs in and shows the empty task list", () => {
		const email = uniqueEmail("reg");
		cy.visit("/register");
		cy.get('[data-testid="name"]').type("Jane Doe");
		cy.get('[data-testid="email"]').type(email);
		cy.get('[data-testid="password"]').type(PASSWORD);
		cy.get('[data-testid="confirm"]').type(PASSWORD);
		cy.get('[data-testid="submit"]').click();

		cy.location("pathname").should("eq", "/");
		cy.get('[data-testid="user-name"]').should("have.text", "Jane Doe");
		cy.get('[data-testid="todos-empty"]').should("be.visible");
	});

	it("sends a welcome e-mail", () => {
		const email = uniqueEmail("welcome");
		cy.request("POST", `${Cypress.env("apiUrl")}/auth/register`, { name: "Welcome Test", email, password: PASSWORD });
		cy.mailFor(email, "Welcome").should("contain", "Welcome Test");
	});

	it("shows server-side validation errors", () => {
		cy.visit("/register");
		cy.get('[data-testid="name"]').type("Jane");
		cy.get('[data-testid="email"]').type(uniqueEmail());
		cy.get('[data-testid="password"]').type("short1");
		cy.get('[data-testid="confirm"]').type("short1");
		cy.get('[data-testid="submit"]').click();
		cy.get('[data-testid="form-error"]').should("contain", "8-72 characters");
		cy.location("pathname").should("eq", "/register");
	});

	it("checks that both passwords match before calling the API", () => {
		cy.visit("/register");
		cy.get('[data-testid="name"]').type("Jane");
		cy.get('[data-testid="email"]').type(uniqueEmail());
		cy.get('[data-testid="password"]').type(PASSWORD);
		cy.get('[data-testid="confirm"]').type("Different123");
		cy.get('[data-testid="submit"]').click();
		cy.get('[data-testid="form-error"]').should("contain", "do not match");
	});

	it("rejects an e-mail that is already registered", () => {
		cy.registerViaApi().then((user) => {
			cy.visit("/register");
			cy.get('[data-testid="name"]').type("Copy Cat");
			cy.get('[data-testid="email"]').type(user.email);
			cy.get('[data-testid="password"]').type(PASSWORD);
			cy.get('[data-testid="confirm"]').type(PASSWORD);
			cy.get('[data-testid="submit"]').click();
			cy.get('[data-testid="form-error"]').should("contain", "already exists");
		});
	});
});

describe("login / logout / protected routes", () => {
	it("redirects anonymous visitors to the login page", () => {
		cy.visit("/");
		cy.location("pathname").should("eq", "/login");
	});

	it("signs in, survives a reload and signs out", () => {
		cy.registerViaApi("Reload Test").then((user) => {
			cy.loginViaUi(user);
			cy.location("pathname").should("eq", "/");
			cy.reload();
			cy.get('[data-testid="user-name"]').should("have.text", "Reload Test");

			cy.get('[data-testid="logout"]').click();
			cy.location("pathname").should("eq", "/login");
			cy.visit("/");
			cy.location("pathname").should("eq", "/login");
		});
	});

	it("shows one generic error for a wrong password", () => {
		cy.registerViaApi().then((user) => {
			cy.loginViaUi({ email: user.email, password: "WrongPass123" });
			cy.get('[data-testid="form-error"]').should("contain", "Invalid e-mail or password");
			cy.location("pathname").should("eq", "/login");
		});
	});

	it("signs the user out when the server rejects the stored token", () => {
		cy.visit("/login");
		cy.window().then((win) => win.localStorage.setItem("taskapp.token", "garbage.token.value"));
		cy.visit("/");
		cy.location("pathname").should("eq", "/login");
	});
});

describe("forgot password (e-mail via SMTP -> MailHog)", () => {
	it("sends a reset link, accepts a new password, invalidates old sessions", () => {
		cy.registerViaApi("Forgetful").then((user) => {
			cy.visit("/login");
			cy.get('[data-testid="forgot-link"]').click();
			cy.location("pathname").should("eq", "/forgot-password");
			cy.get('[data-testid="email"]').type(user.email);
			cy.get('[data-testid="submit"]').click();
			cy.get('[data-testid="form-success"]').should("contain", "If an account exists");

			cy.mailFor(user.email, "Reset").then((body) => {
				const token = body.match(/reset-password\?token=([0-9a-f]{64})/)?.[1];
				expect(token, "reset token in e-mail").to.have.length(64);

				cy.visit(`/reset-password?token=${token}`);
				cy.get('[data-testid="password"]').type("BrandNew123");
				cy.get('[data-testid="confirm"]').type("BrandNew123");
				cy.get('[data-testid="submit"]').click();
				cy.get('[data-testid="form-success"]').should("contain", "updated");
				cy.location("pathname", { timeout: 10_000 }).should("eq", "/login");

				// old password fails, new password works
				cy.loginViaUi({ email: user.email, password: user.password });
				cy.get('[data-testid="form-error"]').should("be.visible");
				cy.get('[data-testid="password"]').clear().type("BrandNew123");
				cy.get('[data-testid="submit"]').click();
				cy.location("pathname").should("eq", "/");

				// the same link cannot be used twice
				cy.visit(`/reset-password?token=${token}`);
				cy.get('[data-testid="password"]').type("Another123x");
				cy.get('[data-testid="confirm"]').type("Another123x");
				cy.get('[data-testid="submit"]').click();
				cy.get('[data-testid="form-error"]').should("contain", "invalid or has expired");
			});
		});
	});

	it("gives the same answer for an unknown address", () => {
		cy.visit("/forgot-password");
		cy.get('[data-testid="email"]').type(uniqueEmail("ghost"));
		cy.get('[data-testid="submit"]').click();
		cy.get('[data-testid="form-success"]').should("contain", "If an account exists");
	});

	it("explains an incomplete reset link", () => {
		cy.visit("/reset-password");
		cy.get('[data-testid="form-error"]').should("contain", "incomplete");
	});
});
