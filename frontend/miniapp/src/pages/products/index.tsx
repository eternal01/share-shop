// 商品列表 —— 用 ProductCard 行式布局
//
// 顶部搜索条 + 列表

import React from 'react';
import { View, Input, Text } from '@tarojs/components';
import Taro from '@tarojs/taro';
import { productService } from '@/services';
import type { Product } from '@/types/api';
import ProductCard from '@/components/ProductCard';

export default function Products() {
  const [keyword, setKeyword] = React.useState('');
  const [data, setData] = React.useState<Product[]>([]);
  const [loading, setLoading] = React.useState(false);

  const load = React.useCallback(async () => {
    setLoading(true);
    try {
      const reply = await productService.list({ keyword, page: 1, pageSize: 50, status: 'on_sale' });
      setData(reply.products ?? []);
    } finally {
      setLoading(false);
    }
  }, [keyword]);

  React.useEffect(() => {
    load();
  }, [load]);

  return (
    <View className="container">
      {/* 搜索条 */}
      <View className="card" style={{ padding: '16rpx 24rpx', display: 'flex', alignItems: 'center' }}>
        <Input
          placeholder="🔍 搜索商品名 / SKU"
          value={keyword}
          onInput={(e) => setKeyword(e.detail.value)}
          onConfirm={load}
          style={{ flex: 1, fontSize: '28rpx' }}
        />
        {keyword ? (
          <Text
            className="muted"
            style={{ marginLeft: '12rpx' }}
            onClick={() => {
              setKeyword('');
              setTimeout(load, 0);
            }}
          >
            清除
          </Text>
        ) : null}
      </View>

      {/* 结果计数 */}
      <View className="row-between mb-12">
        <Text className="title-h2">全部商品</Text>
        <Text className="muted">{loading ? '加载中...' : `共 ${data.length} 件`}</Text>
      </View>

      {data.map((p) => (
        <ProductCard
          key={p.id}
          product={p}
          onClick={() => Taro.navigateTo({ url: `/pages/product-detail/index?id=${p.id}` })}
        />
      ))}

      {!loading && data.length === 0 && (
        <View className="empty">
          <View className="empty__icon">📦</View>
          <View>暂无商品</View>
        </View>
      )}
    </View>
  );
}
