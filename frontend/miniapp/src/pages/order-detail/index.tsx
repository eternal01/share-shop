// 订单详情 —— 大标题 + 状态；商品明细行；底部主操作

import React from 'react';
import { View, Text, Button } from '@tarojs/components';
import Taro from '@tarojs/taro';
import { orderService } from '@/services';
import type { Order } from '@/types/api';

const STATUS_NAME: Record<string, { label: string; cls: string }> = {
  created:   { label: '待支付', cls: 'status-created' },
  paid:      { label: '已支付', cls: 'status-paid' },
  shipped:   { label: '已发货', cls: 'status-shipped' },
  completed: { label: '已完成', cls: 'status-completed' },
  canceled:  { label: '已取消', cls: 'status-canceled' },
};

const fmt = (v: string) => `¥${(Number(v) / 100).toFixed(2)}`;

export default function OrderDetail() {
  const [order, setOrder] = React.useState<Order | null>(null);
  const [busy, setBusy] = React.useState(false);
  const id = Taro.getCurrentInstance().router?.params?.id ?? '';

  const load = React.useCallback(async () => {
    if (!id) return;
    setOrder(await orderService.get(id).catch(() => null));
  }, [id]);

  React.useEffect(() => {
    load();
  }, [load]);

  const onPay = () => {
    Taro.showModal({
      title: '支付',
      content: '当前为 mock 模式；接入真实支付后会跳到收银台。',
      showCancel: false,
    });
  };

  const onCancel = async () => {
    if (!order) return;
    setBusy(true);
    try {
      const updated = await orderService.cancel(order.id);
      setOrder(updated);
      Taro.showToast({ title: '已取消', icon: 'success' });
    } finally {
      setBusy(false);
    }
  };

  if (!order) {
    return (
      <View className="container">
        <View className="empty">
          <View className="empty__icon">⏳</View>
          <View>加载中...</View>
        </View>
      </View>
    );
  }

  const st = STATUS_NAME[order.status] ?? { label: order.status, cls: '' };

  return (
    <View style={{ paddingBottom: '180rpx' }}>
      {/* 顶部状态 Hero */}
      <View
        style={{
          background: order.status === 'paid' ? 'linear-gradient(135deg, #52c41a, #95de64)' : 'linear-gradient(135deg, #1677ff, #69b1ff)',
          padding: '60rpx 32rpx',
          color: '#fff',
        }}
      >
        <Text style={{ fontSize: '44rpx', fontWeight: 600 }}>{st.label}</Text>
        <View style={{ marginTop: '12rpx' }}>
          <Text style={{ fontSize: '26rpx', opacity: 0.9 }}>订单 #{order.id}</Text>
        </View>
        <View style={{ marginTop: '8rpx' }}>
          <Text style={{ fontSize: '24rpx', opacity: 0.85 }}>
            {order.createdAt ? new Date(Number(order.createdAt) * 1000).toLocaleString() : '-'}
          </Text>
        </View>
      </View>

      {/* 商品明细 */}
      <View className="card">
        <Text className="title-h3 mb-12">商品明细</Text>
        {(order.items ?? []).map((it, i) => (
          <View
            key={`${it.productId}-${i}`}
            className="row-between"
            style={{ padding: '16rpx 0', borderBottom: i < (order.items?.length ?? 0) - 1 ? '1rpx solid #f5f5f5' : 'none' }}
          >
            <View>
              <Text style={{ fontSize: '28rpx' }}>商品 {it.productId}</Text>
              <View style={{ marginTop: '4rpx' }}>
                <Text className="muted" style={{ fontSize: '24rpx' }}>× {it.quantity}</Text>
              </View>
            </View>
            <Text style={{ color: '#ff4d4f', fontWeight: 500 }}>{fmt(it.unitPrice)}</Text>
          </View>
        ))}
        <View className="row-between" style={{ marginTop: '24rpx' }}>
          <Text className="muted">商品合计</Text>
          <Text>{fmt(order.totalAmount)}</Text>
        </View>
        <View className="row-between" style={{ marginTop: '12rpx' }}>
          <Text className="muted">运费</Text>
          <Text>¥0.00</Text>
        </View>
        <View className="row-between" style={{ marginTop: '16rpx', borderTop: '1rpx solid #f0f0f0', paddingTop: '16rpx' }}>
          <Text style={{ fontWeight: 500 }}>实付</Text>
          <Text className="price-big">
            <Text className="price-big__sym">¥</Text>
            {(Number(order.payAmount) / 100).toFixed(2)}
          </Text>
        </View>
      </View>

      {/* 订单信息 */}
      <View className="card">
        <Text className="title-h3 mb-12">订单信息</Text>
        <View className="row-between" style={{ marginBottom: '8rpx' }}>
          <Text className="muted">用户 ID</Text>
          <Text>{order.userId}</Text>
        </View>
        <View className="row-between" style={{ marginBottom: '8rpx' }}>
          <Text className="muted">支付方式</Text>
          <Text>{order.paymentMethod ?? '微信支付'}</Text>
        </View>
        {order.shareToken ? (
          <View className="row-between">
            <Text className="muted">分享 token</Text>
            <Text style={{ fontSize: '22rpx' }}>{order.shareToken}</Text>
          </View>
        ) : null}
      </View>

      {/* 粘性底栏 */}
      {(order.status === 'created' || order.status === 'paid') && (
        <View className="footer-bar">
          {order.status === 'created' && (
            <>
              <View className="footer-bar__btn">
                <Button onClick={onCancel} loading={busy} style={{ background: '#fff5f5', color: '#ff4d4f', border: 'none' }}>
                  取消订单
                </Button>
              </View>
              <View className="footer-bar__btn">
                <Button type="primary" onClick={onPay} style={{ background: '#ff4d4f', border: 'none' }}>
                  立即支付 {fmt(order.payAmount)}
                </Button>
              </View>
            </>
          )}
          {order.status === 'paid' && (
            <View className="footer-bar__btn">
              <Button type="primary" onClick={() => Taro.showToast({ title: '催单已通知商家', icon: 'success' })}>
                催发货
              </Button>
            </View>
          )}
        </View>
      )}
    </View>
  );
}
