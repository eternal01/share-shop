// 阶段 6-1：admin 路由表
//
// 守卫：
//   - 未登录 -> 重定向到 /login
//   - 已登录访问 /login -> 重定向到 /
//
// 懒加载：每个页面 React.lazy，dev/build 都按需 chunk。

import React, { Suspense } from 'react';
import { Navigate, type RouteObject } from 'react-router-dom';
import { Spin } from 'antd';
import AdminLayout from '@/layouts/AdminLayout';
import { useAuthStore, selectIsLoggedIn } from '@/stores/auth';

const Login = React.lazy(() => import('@/pages/Login'));
const Dashboard = React.lazy(() => import('@/pages/Dashboard'));
const Users = React.lazy(() => import('@/pages/Users'));
const Products = React.lazy(() => import('@/pages/Products'));
const Orders = React.lazy(() => import('@/pages/Orders'));
const Shares = React.lazy(() => import('@/pages/Shares'));
const Marketing = React.lazy(() => import('@/pages/Marketing'));
const Gateway = React.lazy(() => import('@/pages/Gateway'));

function RequireAuth({ children }: { children: React.ReactNode }) {
  const ok = useAuthStore(selectIsLoggedIn);
  if (!ok) return <Navigate to="/login" replace />;
  return <>{children}</>;
}

function GuestOnly({ children }: { children: React.ReactNode }) {
  const ok = useAuthStore(selectIsLoggedIn);
  if (ok) return <Navigate to="/" replace />;
  return <>{children}</>;
}

const Fallback = (
  <div style={{ display: 'flex', justifyContent: 'center', padding: 80 }}>
    <Spin size="large" />
  </div>
);

export const routes: RouteObject[] = [
  {
    path: '/login',
    element: (
      <Suspense fallback={Fallback}>
        <GuestOnly>
          <Login />
        </GuestOnly>
      </Suspense>
    ),
  },
  {
    path: '/',
    element: (
      <RequireAuth>
        <AdminLayout />
      </RequireAuth>
    ),
    children: [
      {
        index: true,
        element: (
          <Suspense fallback={Fallback}>
            <Dashboard />
          </Suspense>
        ),
      },
      {
        path: 'users',
        element: (
          <Suspense fallback={Fallback}>
            <Users />
          </Suspense>
        ),
      },
      {
        path: 'products',
        element: (
          <Suspense fallback={Fallback}>
            <Products />
          </Suspense>
        ),
      },
      {
        path: 'orders',
        element: (
          <Suspense fallback={Fallback}>
            <Orders />
          </Suspense>
        ),
      },
      {
        path: 'shares',
        element: (
          <Suspense fallback={Fallback}>
            <Shares />
          </Suspense>
        ),
      },
      {
        path: 'marketing',
        element: (
          <Suspense fallback={Fallback}>
            <Marketing />
          </Suspense>
        ),
      },
      {
        path: 'gateway',
        element: (
          <Suspense fallback={Fallback}>
            <Gateway />
          </Suspense>
        ),
      },
    ],
  },
  { path: '*', element: <Navigate to="/" replace /> },
];
