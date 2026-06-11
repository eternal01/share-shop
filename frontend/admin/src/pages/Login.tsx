// 阶段 6-1：admin 登录页
//
// 调 authApi.login 拿 token，存到 auth store，跳到 /。
// 用 antd Card + Form，最简版，只 username/password。

import React from 'react';
import { Card, Form, Input, Button, Typography, message } from 'antd';
import { LockOutlined, UserOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { authApi } from '@/services';
import { useAuthStore } from '@/stores/auth';

interface LoginForm {
  username: string;
  password: string;
}

export default function Login() {
  const [form] = Form.useForm<LoginForm>();
  const [loading, setLoading] = React.useState(false);
  const navigate = useNavigate();
  const setAuth = useAuthStore((s) => s.setAuth);

  const onFinish = async (values: LoginForm) => {
    setLoading(true);
    try {
      const { data } = await authApi.login(values);
      setAuth({
        token: data.token,
        refreshToken: data.refreshToken,
        userId: data.userId,
        role: data.role,
      });
      message.success('登录成功');
      navigate('/', { replace: true });
    } catch {
      // http 拦截器已弹 message
    } finally {
      setLoading(false);
    }
  };

  return (
    <div
      style={{
        minHeight: '100vh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        background: 'linear-gradient(135deg, #1677ff 0%, #69b1ff 100%)',
      }}
    >
      <Card style={{ width: 380 }} bordered={false}>
        <Typography.Title level={3} style={{ textAlign: 'center', marginBottom: 32 }}>
          Share Shop Admin
        </Typography.Title>
        <Form<LoginForm>
          form={form}
          layout="vertical"
          onFinish={onFinish}
          initialValues={{ username: '', password: '' }}
        >
          <Form.Item
            label="用户名"
            name="username"
            rules={[{ required: true, message: '请输入用户名' }]}
          >
            <Input prefix={<UserOutlined />} placeholder="admin" autoComplete="username" />
          </Form.Item>
          <Form.Item
            label="密码"
            name="password"
            rules={[{ required: true, message: '请输入密码' }]}
          >
            <Input.Password prefix={<LockOutlined />} placeholder="••••••" autoComplete="current-password" />
          </Form.Item>
          <Form.Item>
            <Button type="primary" htmlType="submit" loading={loading} block>
              登录
            </Button>
          </Form.Item>
        </Form>
      </Card>
    </div>
  );
}
