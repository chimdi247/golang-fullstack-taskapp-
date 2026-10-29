describe("tasks: create, complete, delete", () => {
	beforeEach(() => {
		cy.registerViaApi("Task Owner").then((user) => {
			cy.wrap(user).as("user");
			cy.loginViaUi(user);
			cy.location("pathname").should("eq", "/");
		});
	});

	it("adds, completes and deletes a task", () => {
		cy.get('[data-testid="todo-input"]').type("Write the e2e tests");
		cy.get('[data-testid="todo-add"]').click();

		cy.get('[data-testid="todo-item"]').should("have.length", 1).and("contain", "Write the e2e tests").and("contain", "In Progress");
		cy.get('[data-testid="todo-complete"]').click();
		cy.get('[data-testid="todo-item"]').should("contain", "Done");

		cy.get('[data-testid="todo-delete"]').click();
		cy.get('[data-testid="todo-item"]').should("not.exist");
		cy.get('[data-testid="todos-empty"]').should("be.visible");
	});

	it("does not add blank tasks", () => {
		cy.get('[data-testid="todo-input"]').type("   ");
		cy.get('[data-testid="todo-add"]').click();
		cy.get('[data-testid="todo-item"]').should("not.exist");
	});

	it("keeps tasks across a reload", () => {
		cy.get('[data-testid="todo-input"]').type("Persistent task");
		cy.get('[data-testid="todo-add"]').click();
		cy.get('[data-testid="todo-item"]').should("have.length", 1);
		cy.reload();
		cy.get('[data-testid="todo-item"]').should("have.length", 1).and("contain", "Persistent task");
	});
});

describe("tasks are private to each user", () => {
	it("a second user never sees the first user's tasks (UI and API)", () => {
		cy.registerViaApi("Alice").then((alice) => {
			cy.addTasksViaApi(alice, "alice: secret plan", "alice: buy milk");

			cy.registerViaApi("Bob").then((bob) => {
				cy.addTasksViaApi(bob, "bob: write report");

				// Alice sees exactly hers
				cy.loginViaUi(alice);
				cy.get('[data-testid="todo-item"]').should("have.length", 2);
				cy.contains("bob:").should("not.exist");
				cy.get('[data-testid="logout"]').click();

				// Bob signs in on the same browser: no trace of Alice's tasks (cache cleared on logout)
				cy.loginViaUi(bob);
				cy.get('[data-testid="todo-item"]').should("have.length", 1).and("contain", "bob: write report");
				cy.contains("alice:").should("not.exist");

				// and the API agrees
				cy.request({ url: `${Cypress.env("apiUrl")}/todos`, headers: { Authorization: `Bearer ${bob.token}` } })
					.its("body")
					.should("have.length", 1);
			});
		});
	});

	it("Bob cannot touch Alice's task through the API (404), and it is unchanged", () => {
		cy.registerViaApi("Alice").then((alice) => {
			cy.request({ method: "POST", url: `${Cypress.env("apiUrl")}/todos`, headers: { Authorization: `Bearer ${alice.token}` }, body: { body: "private" } }).then((created) => {
				const id = created.body._id;
				cy.registerViaApi("Bob").then((bob) => {
					const headers = { Authorization: `Bearer ${bob.token}` };
					cy.request({ method: "PATCH", url: `${Cypress.env("apiUrl")}/todos/${id}`, headers, failOnStatusCode: false }).its("status").should("eq", 404);
					cy.request({ method: "DELETE", url: `${Cypress.env("apiUrl")}/todos/${id}`, headers, failOnStatusCode: false }).its("status").should("eq", 404);
				});
				cy.request({ url: `${Cypress.env("apiUrl")}/todos`, headers: { Authorization: `Bearer ${alice.token}` } })
					.its("body.0.completed")
					.should("eq", false);
			});
		});
	});
});
