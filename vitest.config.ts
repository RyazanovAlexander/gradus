// The tests of the interface. The project node runs them in Node, with no document; the screens
// are to be tested in Chromium, a project of their own. The coverage goes to coverage/lcov.info,
// beside coverage/go.out of ci-test, which it must not erase: CI sends both to Codecov.
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

export default defineConfig({
    plugins: [react()],
    test: {
        projects: [
            {
                extends: true,
                test: {
                    name: 'node',
                    environment: 'node',
                    include: ['web/src/**/*.test.{ts,tsx}'],
                },
            },
        ],
        coverage: {
            provider: 'v8',
            include: ['web/src/**/*.{ts,tsx}'],
            // main.tsx puts the interface into the page's document, which Node has not: it is
            // left out until the project in Chromium, which has one, tests it.
            exclude: ['web/src/**/*.test.{ts,tsx}', 'web/src/main.tsx'],
            reporter: ['lcovonly', 'text-summary'],
            reportsDirectory: 'coverage',
            clean: false,
        },
    },
});
