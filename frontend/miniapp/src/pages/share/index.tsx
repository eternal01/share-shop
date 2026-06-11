// 分享管理 —— 1/2/3 级分明卡片 + 推广链接生成（带"复制"按钮）

import React from 'react';
import { View, Text, Button } from '@tarojs/components';
import Taro from '@tarojs/taro';
import { shareService } from '@/services';
import type { DistributionNode } from '@/types/api';
import { AuthStore } from '@/stores/auth';

const fmtC = (v?: string) => (v ? `¥${(Number(v) / 100).toFixed(2)}` : '¥0.00');

export default function Share() {
  const [nodes, setNodes] = React.useState<DistributionNode[]>([]);
  const [loading, setLoading] = React.useState(false);
  const [genBusy, setGenBusy] = React.useState(false);
  const [latestToken, setLatestToken] = React.useState<string | null>(null);

  const load = React.useCallback(async () => {
    const uid = AuthStore.getUserId();
    if (!uid) {
      Taro.navigateTo({ url: '/pages/login/index' });
      return;
    }
    setLoading(true);
    try {
      const d = await shareService.distribution(uid);
      setNodes(d.nodes ?? []);
    } finally {
      setLoading(false);
    }
  }, []);

  React.useEffect(() => {
    load();
  }, [load]);

  const onGenerate = async () => {
    const uid = AuthStore.getUserId();
    if (!uid) {
      Taro.navigateTo({ url: '/pages/login/index' });
      return;
    }
    setGenBusy(true);
    try {
      const s = await shareService.create({
        userId: uid,
        productId: '0',
        channel: 'wechat',
      });
      setLatestToken(s.shareToken);
      Taro.setClipboardData({
        data: s.shareToken,
        success: () => Taro.showToast({ title: '推广 token 已复制', icon: 'success' }),
      });
    } catch {
      // ignore
    } finally {
      setGenBusy(false);
    }
  };

  const onCopy = (token: string) => {
    Taro.setClipboardData({
      data: token,
      success: () => Taro.showToast({ title: '已复制', icon: 'success' }),
    });
  };

  // 按 level 分组
  const grouped = nodes.reduce<Record<number, DistributionNode[]>>((acc, n) => {
    const lv = n.level ?? 0;
    if (!acc[lv]) acc[lv] = [];
    acc[lv].push(n);
    return acc;
  }, {});

  const levelSummary = [
    { lv: 1, ratio: '10%' },
    { lv: 2, ratio: '5%' },
    { lv: 3, ratio: '2%' },
  ];

  return (
    <View className="container">
      <Text className="title-h1">分销中心</Text>
      <View style={{ marginTop: '8rpx' }}>
        <Text className="muted">1 级 10% · 2 级 5% · 3 级 2%</Text>
      </View>

      {/* 推广链接生成 */}
      <View className="card mt-24">
        <View className="row-between">
          <Text className="title-h3">推广链接</Text>
          <Text className="muted" style={{ fontSize: '22rpx' }}>下单时自动带入分佣</Text>
        </View>
        <View style={{ marginTop: '20rpx', padding: '20rpx', background: '#f6f8fa', borderRadius: '12rpx' }}>
          {latestToken ? (
            <View className="row-between">
              <Text style={{ fontSize: '24rpx', wordBreak: 'break-all', flex: 1 }}>{latestToken}</Text>
              <Text
                className="muted"
                style={{ marginLeft: '16rpx', color: '#1677ff' }}
                onClick={() => onCopy(latestToken)}
              >
                复制
              </Text>
            </View>
          ) : (
            <Text className="muted">点击下方按钮生成你的专属推广 token</Text>
          )}
        </View>
        <View style={{ marginTop: '20rpx' }}>
          <Button
            type="primary"
            loading={genBusy}
            onClick={onGenerate}
            style={{ background: '#1677ff', border: 'none' }}
          >
            {latestToken ? '重新生成' : '生成推广链接'}
          </Button>
        </View>
      </View>

      {/* 三级佣金比例 */}
      <View className="row mt-24 mb-12" style={{ gap: '12rpx' }}>
        {levelSummary.map((s) => {
          const count = grouped[s.lv]?.length ?? 0;
          return (
            <View
              key={s.lv}
              className="card"
              style={{ flex: 1, padding: '20rpx', textAlign: 'center' }}
            >
              <Text className="muted" style={{ fontSize: '22rpx' }}>第 {s.lv} 级</Text>
              <View style={{ marginTop: '8rpx' }}>
                <Text style={{ fontSize: '36rpx', color: '#ff4d4f', fontWeight: 600 }}>{count}</Text>
              </View>
              <View style={{ marginTop: '4rpx' }}>
                <Text className="muted" style={{ fontSize: '22rpx' }}>佣金 {s.ratio}</Text>
              </View>
            </View>
          );
        })}
      </View>

      {/* 分销网络列表 */}
      <View className="row-between mb-12">
        <Text className="title-h2">我的分销网络</Text>
        <Text className="muted">{loading ? '加载中...' : `共 ${nodes.length} 人`}</Text>
      </View>

      {Object.keys(grouped)
        .sort()
        .map((lv) => (
          <View key={lv} className="card">
            <View className="row-between mb-12">
              <Text className="title-h3">第 {lv} 级</Text>
              <Text className="muted">{grouped[Number(lv)].length} 人</Text>
            </View>
            {grouped[Number(lv)].map((n) => (
              <View
                key={n.userId}
                className="row-between"
                style={{ padding: '12rpx 0', borderTop: '1rpx solid #f5f5f5' }}
              >
                <View>
                  <Text style={{ fontSize: '28rpx' }}>{n.nickname ?? `用户 #${n.userId}`}</Text>
                </View>
                <Text style={{ color: '#ff4d4f', fontWeight: 500, fontSize: '26rpx' }}>
                  {fmtC(n.commission)}
                </Text>
              </View>
            ))}
          </View>
        ))}

      {!loading && nodes.length === 0 && (
        <View className="empty">
          <View className="empty__icon">🌐</View>
          <View>还没有下级，去分享商品吧</View>
        </View>
      )}
    </View>
  );
}
