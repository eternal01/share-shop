// 阶段 6-1：admin 根组件
//
// 只挂 RouterProvider + ConfigProvider（antd 中文 + 主题色）。
// 不在这里读 token：路由守卫/拦截器各自拿，避免初始化时序问题。

import { RouterProvider, createBrowserRouter } from 'react-router-dom';
import { ConfigProvider, App as AntApp } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import { routes } from './router';

const router = createBrowserRouter(routes);

export default function App() {
  return (
    <ConfigProvider
      locale={zhCN}
      theme={{
        token: { colorPrimary: '#1677ff', borderRadius: 4, fontSize: 13 },
        components: {
          Table: { headerBg: '#fafafa', headerSplitColor: 'transparent' },
          Card: { borderRadiusLG: 4 },
          Button: { borderRadius: 4 },
        },
      }}
    >
      <AntApp>
        <RouterProvider router={router} />
      </AntApp>
    </ConfigProvider>
  );
}
