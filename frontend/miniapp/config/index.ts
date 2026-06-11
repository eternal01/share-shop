// Taro 3 项目配置
// 阶段 6-2：miniapp 构建入口

import { defineConfig } from '@tarojs/cli';

export default defineConfig(async (ctx, mode) => {
  return {
    projectName: 'share-shop-miniapp',
    date: '2026-6-11',
    designWidth: 750,
    deviceRatio: { 640: 2.34 / 2, 750: 1, 828: 1.81 / 2, 375: 2 / 1 },
    sourceRoot: 'src',
    outputRoot: 'dist',
    plugins: ['@tarojs/plugin-framework-react'],
    defineConstants: {},
    copy: { patterns: [], options: {} },
    framework: 'react',
    compiler: 'webpack5',
    cache: { enable: false },
    sass: { resource: [] },
    mini: {
      webpackChain(chain: unknown) {
        // 阶段 6-2：可在此自定义 webpack 链
      },
      postcss: { autoprefixer: { enable: false } },
    },
    h5: {
      publicPath: '/',
      staticDirectory: 'static',
      output: { filename: 'js/[name].[hash:8].js', chunkFilename: 'js/[name].[chunkhash:8].js' },
    },
    // 让 webpack 解析 `@/*` → `src/*`（与 tsconfig.json paths 一致）
    alias: {
      '@': require('path').resolve(__dirname, '..', 'src'),
    },
  };
});
