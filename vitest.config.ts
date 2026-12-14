// The tests of the interface and of the check of the npm licenses, tools/licenses/, in two projects.
// node runs in Node, with no document: the logic, and what renders to HTML on the server's side.
// chromium runs the files *.browser.test.tsx in Chrome Headless Shell, the browser of the toolchain
// stage of .devcontainer/Dockerfile, which playwright finds by PLAYWRIGHT_BROWSERS_PATH: the screens
// in a real page, with real events (DECISIONS.md, entry 24). The coverage of both goes to
// coverage/lcov.info, beside coverage/go.out of ci-test, which it must not erase: CI sends both to
// Codecov.
import react from '@vitejs/plugin-react';
import { playwright } from '@vitest/browser-playwright';
import { defineConfig } from 'vitest/config';

const browserTests = 'web/src/**/*.browser.test.{ts,tsx}';

export default defineConfig({
    plugins: [react()],
    test: {
        projects: [
            {
                extends: true,
                test: {
                    name: 'node',
                    environment: 'node',
                    include: ['web/src/**/*.test.{ts,tsx}', 'tools/licenses/**/*.test.ts'],
                    exclude: [browserTests],
                },
            },
            {
                extends: true,
                test: {
                    name: 'chromium',
                    setupFiles: ['web/src/languages.setup.ts'],
                    include: [browserTests],
                    browser: {
                        enabled: true,
                        provider: playwright(),
                        headless: true,
                        instances: [{ browser: 'chromium' }],
                    },
                },
            },
        ],
        coverage: {
            provider: 'v8',
            include: ['web/src/**/*.{ts,tsx}', 'tools/licenses/**/*.ts'],
            exclude: ['**/*.test.{ts,tsx}', 'web/src/languages.setup.ts'],
            reporter: ['lcovonly', 'text-summary'],
            reportsDirectory: 'coverage',
            clean: false,
        },
    },
});
