/// <reference types="vitest/config" />
import path from 'node:path';
import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig(({ mode }) => {
  // loadEnv reads .env, .env.local and .env.[mode] (process.env only sees the shell).
  const env = loadEnv(mode, process.cwd(), '');
  // The bundle's VITE_API_URL is a path (/api/v1), so the dev proxy needs its own host.
  const proxyTarget = env.DEV_PROXY_TARGET || 'http://localhost:8080';

  return {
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
          target: proxyTarget,
          changeOrigin: false
        },
        '/sandbox': {
          target: proxyTarget,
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
  };
});
