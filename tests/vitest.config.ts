import { defineConfig } from "vitest/config";

// Frontend unit tests (pure TypeScript logic of client-reactjs/src). The Go unit tests live next to the Go code
// (backend-golang/internal/**/_test.go) - run them with `npm run test:unit:go` (docker) or `go test ./...`.
export default defineConfig({
	test: {
		include: ["unit/**/*.test.ts"],
		environment: "jsdom",
		globals: true,
		reporters: ["default", "junit"],
		outputFile: { junit: "./reports/unit-frontend-junit.xml" },
	},
});
