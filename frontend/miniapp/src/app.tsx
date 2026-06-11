// 阶段 6-2：Taro app 入口
//
// 启动时从本地缓存读 token / user 信息；不强制要求已登录（首页可匿名访问）。
// 全局错误监听：网络错误 / 业务错误统一 toast。

import React from 'react';
import { AuthStore } from '@/stores/auth';

export default function App(props: { children?: React.ReactNode }) {
  // 启动时读持久化登录态
  React.useEffect(() => {
    AuthStore.hydrate();
  }, []);

  return props.children as React.ReactElement;
}
