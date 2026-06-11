// 个人中心 —— 头像 + 角色 + 4 个入口卡 + 登出按钮

import { View, Text, Button } from '@tarojs/components';
import Taro from '@tarojs/taro';
import { AuthStore } from '@/stores/auth';
import { authService } from '@/services';

interface MenuRow {
  key: string;
  label: string;
  desc?: string;
  onClick: () => void;
}

export default function Profile() {
  const loggedIn = AuthStore.isLoggedIn();
  const userId = AuthStore.getUserId();
  const role = AuthStore.getRole();

  const onLogin = () => Taro.navigateTo({ url: '/pages/login/index' });

  const onLogout = () => {
    Taro.showModal({
      title: '退出登录',
      content: '确定要退出当前账号吗？',
      success: ({ confirm }) => {
        if (confirm) {
          authService.logout();
          Taro.showToast({ title: '已登出', icon: 'success' });
          setTimeout(() => Taro.reLaunch({ url: '/pages/index/index' }), 500);
        }
      },
    });
  };

  const menu: MenuRow[] = [
    {
      key: 'orders',
      label: '我的订单',
      desc: '查看全部订单',
      onClick: () => Taro.navigateTo({ url: '/pages/orders/index' }),
    },
    {
      key: 'share',
      label: '分销中心',
      desc: '查看下级 / 生成推广链接',
      onClick: () => Taro.navigateTo({ url: '/pages/share/index' }),
    },
    {
      key: 'wallet',
      label: '我的钱包',
      desc: '余额 / 资金流水',
      onClick: () => Taro.navigateTo({ url: '/pages/wallet/index' }),
    },
    {
      key: 'service',
      label: '联系客服',
      desc: '工作日 9:00 - 18:00',
      onClick: () => Taro.showToast({ title: '客服暂未接入', icon: 'none' }),
    },
  ];

  return (
    <View className="container">
      {/* 顶部 Hero */}
      <View className="profile-header">
        <View className="profile-avatar">
          {(role || (loggedIn ? 'U' : 'G')).charAt(0).toUpperCase()}
        </View>
        <View>
          <Text className="profile-name">
            {loggedIn ? `用户 #${userId}` : '未登录'}
          </Text>
          <View style={{ marginTop: '8rpx' }}>
            <Text className="profile-role">
              {loggedIn ? `角色: ${role || 'user'}` : '点击下方按钮登录'}
            </Text>
          </View>
        </View>
      </View>

      {/* 入口菜单 */}
      <View className="menu-list">
        {menu.map((m) => (
          <View key={m.key} className="menu-list__item" onClick={m.onClick}>
            <View>
              <Text style={{ fontSize: '30rpx' }}>{m.label}</Text>
              {m.desc ? (
                <View style={{ marginTop: '4rpx' }}>
                  <Text className="muted" style={{ fontSize: '22rpx' }}>{m.desc}</Text>
                </View>
              ) : null}
            </View>
            <Text className="menu-list__arrow">›</Text>
          </View>
        ))}
      </View>

      {/* 登入 / 登出 */}
      {loggedIn ? (
        <Button
          onClick={onLogout}
          style={{ marginTop: '40rpx', background: '#fff5f5', color: '#ff4d4f', border: 'none' }}
        >
          退出登录
        </Button>
      ) : (
        <Button
          type="primary"
          onClick={onLogin}
          style={{ marginTop: '40rpx', background: '#1677ff', border: 'none' }}
        >
          立即登录
        </Button>
      )}

      <View className="empty">
        <Text className="muted" style={{ fontSize: '22rpx' }}>Share Shop · v0.1.0</Text>
      </View>
    </View>
  );
}
