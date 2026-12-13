/// <reference types="vitest/config" />
import path from 'node:path';
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, 'src')
    }
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: process.env.VITE_API_URL ?? 'http://localhost:8080',
        changeOrigin: false
      },
      '/sandbox': {
        target: process.env.VITE_API_URL ?? 'http://localhost:8080',
        changeOrigin: false
      }
    }
  },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./vitest.setup.ts']
  },
  build: {
    rollupOptions: {
      output: {
        // Keep the long-lived libraries in their own chunks so a page edit does not
        // invalidate the cache for React, charts, dnd-kit or Base UI.
        manualChunks(id: string) {
          if (!id.includes('node_modules')) return;
          if (/node_modules\/(react|react-dom|react-router|scheduler)\//.test(id)) {
            return 'vendor-react';
          }
          if (id.includes('node_modules/recharts') || id.includes('node_modules/d3-')) {
            return 'vendor-charts';
          }
          if (id.includes('node_modules/@dnd-kit')) return 'vendor-dnd';
          if (id.includes('node_modules/@tanstack')) return 'vendor-tanstack';
          if (id.includes('node_modules/@base-ui')) return 'vendor-baseui';
          return;
        }
      }
    }
  }
});
