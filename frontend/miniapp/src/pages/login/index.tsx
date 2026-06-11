// 登录页 —— 居中 Logo + 微信绿按钮 + 协议文案

import React from 'react';
import { View, Button, Text } from '@tarojs/components';
import Taro from '@tarojs/taro';
import { authService } from '@/services';

export default function Login() {
  const [loading, setLoading] = React.useState(false);

  const onWxLogin = async () => {
    setLoading(true);
    try {
      await authService.wxLogin();
      Taro.showToast({ title: '登录成功', icon: 'success' });
      setTimeout(() => Taro.reLaunch({ url: '/pages/index/index' }), 500);
    } catch {
      // http 拦截器已 toast
    } finally {
      setLoading(false);
    }
  };

  const onDevBypass = async () => {
    // dev-only：直接构造一个假 token，方便本地 mock 联调
    // 生产环境会调真 wx.login → 微信服务器 → auth-service
    setLoading(true);
    try {
      authService.devMockLogin?.();
      Taro.showToast({ title: '已 mock 登录', icon: 'success' });
      setTimeout(() => Taro.reLaunch({ url: '/pages/index/index' }), 500);
    } catch {
      Taro.showToast({ title: 'mock 登录失败', icon: 'none' });
    } finally {
      setLoading(false);
    }
  };

  return (
    <View className="container" style={{ paddingTop: '120rpx' }}>
      <View style={{ textAlign: 'center', marginBottom: '100rpx' }}>
        <Text style={{ fontSize: '80rpx' }}>🛍</Text>
        <View style={{ marginTop: '24rpx' }}>
          <Text style={{ fontSize: '56rpx', fontWeight: 700, color: '#1f1f1f' }}>Share Shop</Text>
        </View>
        <View style={{ marginTop: '16rpx' }}>
          <Text className="muted" style={{ fontSize: '26rpx' }}>分享好物 · 一起赚佣</Text>
        </View>
      </View>

      <Button
        type="primary"
        loading={loading}
        onClick={onWxLogin}
        style={{ background: '#07c160', border: 'none', height: '88rpx', lineHeight: '88rpx', fontSize: '30rpx' }}
      >
        微信一键登录
      </Button>

      {process.env.NODE_ENV === 'development' ? (
        <Button
          loading={loading}
          onClick={onDevBypass}
          style={{ marginTop: '24rpx', background: '#fff', color: '#1677ff', border: '1rpx solid #d9d9d9' }}
        >
          开发者 mock 登录（仅 dev）
        </Button>
      ) : null}

      <View style={{ marginTop: '60rpx', textAlign: 'center' }}>
        <Text className="muted" style={{ fontSize: '22rpx' }}>登录即表示同意《用户协议》《隐私政策》</Text>
      </View>
    </View>
  );
}
