import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  plugins: [react()],
  server: {
    host: '0.0.0.0',
    port: 5174,
    watch: {
      // WSL2 的 /mnt 盘不支持可靠的 inotify，使用轮询保证前端热更新生效。
      usePolling: true,
      interval: 1000,
    },
    proxy: {
      '/api': 'http://localhost:9520',
      '/healthz': 'http://localhost:9520',
    },
  },
});
