var _a;
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import path from 'node:path';
// 阶段 6-1：admin 前端构建配置
//
// dev 时通过 Vite proxy 把 /api/* 转发到本地 gateway (默认 8000)，
// 避免 CORS 与跨域 cookie。生产由 nginx / k8s ingress 反代。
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
                target: (_a = process.env.VITE_GATEWAY) !== null && _a !== void 0 ? _a : 'http://127.0.0.1:8000',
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
