import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import path from 'path';

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, 'src'),
    },
  },
  server: {
    port: 5174,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
  css: {
    preprocessorOptions: {
      less: {
        javascriptEnabled: true,
      },
    },
  },
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          'arco-design': ['@arco-design/web-react'],
          'arco-icons': ['@arco-design/web-react/icon'],
          'react-vendor': ['react', 'react-dom', 'react-router-dom'],
          'dayjs': ['dayjs'],
        },
      },
    },
  },
});
