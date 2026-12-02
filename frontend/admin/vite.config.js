var _a;
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import path from 'node:path';
// 阶段 6-1：admin 前端构建配置
//
// dev 和生产均只通过统一 gateway 访问后端。
export default defineConfig({
    plugins: [react()],
    resolve: {
        alias: {
            '@': path.resolve(__dirname, 'src'),
        },
    },
    server: {
        port: 5173,
        host: '0.0.0.0',
        proxy: {
            '/api': {
                target: (_a = process.env.VITE_GATEWAY_API) !== null && _a !== void 0 ? _a : 'http://127.0.0.1:8080',
                changeOrigin: true,
            },
        },
    },
    build: {
        outDir: 'dist',
        sourcemap: false,
        chunkSizeWarningLimit: 1024,
    },
});
