// The build of the interface: web/ into web/dist/, which the Go package web embeds into the binary
// (DECISIONS.md, entry 24). The server sends Content-Security-Policy default-src 'self', so the
// build keeps every file a file: no script inline, no asset turned into a data: address.
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

export default defineConfig({
    root: 'web',
    plugins: [react()],
    build: {
        outDir: 'dist',
        emptyOutDir: true,
        assetsInlineLimit: 0,
        // esbuild minifies the CSS, not lightningcss, whose MPL-2.0 is outside ALLOWED_LICENSES.
        cssMinify: 'esbuild',
    },
    // `npx vite`: the build served with reloads while it is worked on, on 127.0.0.1 alone and not on
    // the ports of `just mockup`, 8157, and `just run`, 8158.
    server: {
        host: '127.0.0.1',
        port: 8159,
        strictPort: true,
    },
});
