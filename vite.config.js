import laravel from 'laravel-vite-plugin';
import { defineConfig } from 'vite';

export default defineConfig({
    plugins: [laravel({
        input: ['resources/js/app.js'],
        refresh: ['resources/views/**'],
        detectTls: false,
    })],
    build: { assetsInlineLimit: 0 },
    server: { host: 'localhost' },
});
