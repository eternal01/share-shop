// 钱包 —— 顶部渐变 Hero（余额大字）+ 流水列表
//
// 后端 user proto 暂无 wallet 字段 → 数据 mock

import React from 'react';
import { View, Text } from '@tarojs/components';
import Taro from '@tarojs/taro';
import { AuthStore } from '@/stores/auth';

interface MockTransaction {
  id: string;
  title: string;
  amount: number; // 单位：分；正=收入 负=支出
  at: string;
}

// mock 流水 — 后端 wallet 字段接入后改为 userService.transactions(uid)
const MOCK_TX: MockTransaction[] = [
  { id: '1', title: '订单 #1024 佣金分成', amount: 1200, at: '06-10 14:22' },
  { id: '2', title: '提现到微信零钱', amount: -5000, at: '06-08 09:15' },
  { id: '3', title: '订单 #1018 佣金分成', amount: 800, at: '06-05 18:40' },
  { id: '4', title: '订单 #1010 退款', amount: -3200, at: '06-02 11:30' },
];

const MOCK_BALANCE = 15680; // 单位：分

export default function Wallet() {
  const [balance] = React.useState(MOCK_BALANCE);

  React.useEffect(() => {
    if (!AuthStore.isLoggedIn()) {
      Taro.navigateTo({ url: '/pages/login/index' });
    }
  }, []);

  return (
    <View className="container">
      {/* Hero 余额卡 */}
      <View className="wallet-hero">
        <Text className="wallet-hero__label">钱包余额（元）</Text>
        <View>
          <Text className="wallet-hero__value">
            <Text className="wallet-hero__value-sym">¥</Text>
            {(balance / 100).toFixed(2)}
          </Text>
        </View>
        <View className="wallet-hero__actions">
          <View
            className="wallet-hero__btn"
            onClick={() => Taro.showToast({ title: '提现暂未开放', icon: 'none' })}
          >
            提现
          </View>
          <View
            className="wallet-hero__btn wallet-hero__btn--solid"
            onClick={() => Taro.showToast({ title: '充值暂未开放', icon: 'none' })}
          >
            充值
          </View>
        </View>
      </View>

      {/* 资金流水 */}
      <View className="card">
        <View className="row-between mb-12">
          <Text className="title-h3">资金流水</Text>
          <Text className="muted">近 30 天</Text>
        </View>
        {MOCK_TX.map((tx, i) => {
          const positive = tx.amount > 0;
          return (
            <View
              key={tx.id}
              className="row-between"
              style={{
                padding: '20rpx 0',
                borderTop: i === 0 ? 'none' : '1rpx solid #f5f5f5',
              }}
            >
              <View>
                <Text style={{ fontSize: '28rpx' }}>{tx.title}</Text>
                <View style={{ marginTop: '4rpx' }}>
                  <Text className="muted" style={{ fontSize: '22rpx' }}>{tx.at}</Text>
                </View>
              </View>
              <Text
                style={{
                  fontSize: '30rpx',
                  fontWeight: 600,
                  color: positive ? '#ff4d4f' : '#1f1f1f',
                }}
              >
                {positive ? '+' : ''}¥{(tx.amount / 100).toFixed(2)}
              </Text>
            </View>
          );
        })}
      </View>

      <View className="empty">
        <Text className="muted" style={{ fontSize: '22rpx' }}>仅显示最近 30 天</Text>
      </View>
    </View>
  );
}
