// 阶段 6-1：admin 主体布局
//
// 用 antd Layout 三段式：左侧菜单 / 顶部 Header / 右侧内容区。
// 菜单从路由元数据自动生成（meta.icon / meta.title）。
// Header 放当前用户 + 登出按钮。
//
// 菜单结构按业务域切分：Dashboard / Users / Products / Orders /
// Shares / Marketing / Gateway。

import React, { useMemo } from 'react';
import { Layout, Menu, Button, Avatar, Dropdown, theme } from 'antd';
import {
  DashboardOutlined,
  UserOutlined,
  ShoppingOutlined,
  FileTextOutlined,
  ShareAltOutlined,
  FireOutlined,
  GatewayOutlined,
  LogoutOutlined,
} from '@ant-design/icons';
import { Outlet, useLocation, useNavigate } from 'react-router-dom';
import { useAuthStore } from '@/stores/auth';
import { authApi } from '@/services/auth';

const { Header, Sider, Content } = Layout;

interface MenuItem {
  key: string;
  icon: React.ReactNode;
  label: string;
  path: string;
}

const MENU: MenuItem[] = [
  { key: '/', icon: <DashboardOutlined />, label: 'Dashboard', path: '/' },
  { key: '/users', icon: <UserOutlined />, label: '用户管理', path: '/users' },
  { key: '/products', icon: <ShoppingOutlined />, label: '商品管理', path: '/products' },
  { key: '/orders', icon: <FileTextOutlined />, label: '订单管理', path: '/orders' },
  { key: '/shares', icon: <ShareAltOutlined />, label: '分享管理', path: '/shares' },
  { key: '/marketing', icon: <FireOutlined />, label: '热门推荐', path: '/marketing' },
  { key: '/gateway', icon: <GatewayOutlined />, label: 'Gateway 调试', path: '/gateway' },
];

export default function AdminLayout() {
  const navigate = useNavigate();
  const location = useLocation();
  const { token: bgToken } = theme.useToken();
  const { userId, role, clear } = useAuthStore();

  // 选中态：匹配最长前缀
  const selectedKey = useMemo(() => {
    const path = location.pathname;
    const match = MENU.filter((m) => m.key === '/' || path.startsWith(m.key))
      .sort((a, b) => b.key.length - a.key.length)[0];
    return match?.key ?? '/';
  }, [location.pathname]);

  const handleLogout = async () => {
    // 现阶段后端没有 logout 接口（token 走 JWT 无状态），直接清本地
    void authApi; // 占位防 noUnused 告警；未来挂 logout RPC
    clear();
    navigate('/login', { replace: true });
  };

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider width={210} theme="dark" breakpoint="lg" collapsible>
        <div className="goadmin-brand">
          <span className="goadmin-brand__dot" />
          Share Shop
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[selectedKey]}
          items={MENU.map((m) => ({ key: m.key, icon: m.icon, label: m.label }))}
          onClick={({ key }) => navigate(key)}
        />
      </Sider>
      <Layout>
        <Header
          style={{
            background: '#fff',
            padding: '0 20px',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            borderBottom: `1px solid ${bgToken.colorBorderSecondary}`,
            height: 48,
            lineHeight: '48px',
          }}
        >
          <div style={{ fontSize: 14, fontWeight: 500, color: '#1f1f1f' }}>
            <span style={{ color: '#999', marginRight: 6 }}>Share Shop</span>/
            {MENU.find((m) => m.key === selectedKey)?.label ?? 'Dashboard'}
          </div>
          <Dropdown
            menu={{
              items: [
                {
                  key: 'logout',
                  icon: <LogoutOutlined />,
                  label: '登出',
                  onClick: handleLogout,
                },
              ],
            }}
            placement="bottomRight"
          >
            <Button type="text" icon={<Avatar size="small" icon={<UserOutlined />} />}>
              {role || 'guest'} · {userId || '-'}
            </Button>
          </Dropdown>
        </Header>
        <Content style={{ margin: 16 }}>
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
}
