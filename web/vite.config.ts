import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

const apiUrl = process.env.API_URL ?? 'http://127.0.0.1:4000';
const proxy = { '/api': { target: apiUrl } };
const port = Number(process.env.WEB_PORT ?? 3000);

export default defineConfig({
  plugins: [react()],
  // The browser sees one origin, as in production where Vercel routes /api.
  server: { port, strictPort: true, proxy },
  preview: { port, strictPort: true, proxy },
  test: {
    environment: 'jsdom',
    include: ['src/**/*.test.{ts,tsx}'],
    setupFiles: ['src/test/setup.ts'],
  },
});
