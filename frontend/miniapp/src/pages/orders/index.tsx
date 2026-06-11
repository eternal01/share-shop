// 订单列表 —— 订单卡片：顶部单号+状态，中部商品简列，底部合计

import React from 'react';
import { View, Text } from '@tarojs/components';
import Taro from '@tarojs/taro';
import { orderService } from '@/services';
import type { Order } from '@/types/api';
import { AuthStore } from '@/stores/auth';

const STATUS_NAME: Record<string, { label: string; cls: string }> = {
  created:   { label: '待支付', cls: 'status-created' },
  paid:      { label: '已支付', cls: 'status-paid' },
  shipped:   { label: '已发货', cls: 'status-shipped' },
  completed: { label: '已完成', cls: 'status-completed' },
  canceled:  { label: '已取消', cls: 'status-canceled' },
};

const fmt = (v: string) => `¥${(Number(v) / 100).toFixed(2)}`;

export default function Orders() {
  const [data, setData] = React.useState<Order[]>([]);
  const [loading, setLoading] = React.useState(false);

  const load = React.useCallback(async () => {
    if (!AuthStore.isLoggedIn()) {
      Taro.navigateTo({ url: '/pages/login/index' });
      return;
    }
    setLoading(true);
    try {
      const reply = await orderService.list({ userId: AuthStore.getUserId(), page: 1, pageSize: 50 });
      setData(reply.orders ?? []);
    } finally {
      setLoading(false);
    }
  }, []);

  React.useEffect(() => {
    load();
  }, [load]);

  return (
    <View className="container">
      <View className="row-between mb-16">
        <Text className="title-h2">我的订单</Text>
        <Text className="muted">{loading ? '加载中...' : `共 ${data.length} 单`}</Text>
      </View>

      {data.map((o) => {
        const st = STATUS_NAME[o.status] ?? { label: o.status, cls: '' };
        return (
          <View
            key={o.id}
            className="card"
            onClick={() => Taro.navigateTo({ url: `/pages/order-detail/index?id=${o.id}` })}
          >
            <View className="row-between">
              <Text style={{ fontSize: '28rpx', fontWeight: 500 }}>订单 #{o.id}</Text>
              <Text className={st.cls} style={{ fontSize: '26rpx', fontWeight: 500 }}>{st.label}</Text>
            </View>

            {/* 商品简列（最多 3 条） */}
            <View className="mt-16">
              {(o.items ?? []).slice(0, 3).map((it, i) => (
                <View key={`${it.productId}-${i}`} className="row-between" style={{ marginBottom: '8rpx' }}>
                  <Text className="muted" style={{ fontSize: '26rpx' }}>商品 {it.productId} × {it.quantity}</Text>
                  <Text style={{ fontSize: '26rpx' }}>{fmt(it.unitPrice)}</Text>
                </View>
              ))}
              {(o.items?.length ?? 0) > 3 ? (
                <Text className="muted" style={{ fontSize: '24rpx' }}>等 {(o.items?.length ?? 0)} 件...</Text>
              ) : null}
            </View>

            {/* 底部合计 */}
            <View className="row-between mt-12" style={{ borderTop: '1rpx solid #f5f5f5', paddingTop: '16rpx' }}>
              <Text className="muted" style={{ fontSize: '24rpx' }}>
                {o.createdAt ? new Date(Number(o.createdAt) * 1000).toLocaleString() : '-'}
              </Text>
              <Text style={{ fontSize: '30rpx', color: '#ff4d4f', fontWeight: 600 }}>
                实付 {fmt(o.payAmount)}
              </Text>
            </View>
          </View>
        );
      })}

      {!loading && data.length === 0 && (
        <View className="empty">
          <View className="empty__icon">📋</View>
          <View>还没有订单</View>
        </View>
      )}
    </View>
  );
}
