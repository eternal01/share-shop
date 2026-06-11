// 首页 —— 得物简化版
//
// 顶部 Banner + 横滑类目（mock）+ 热门商品列表（ProductCard）

import React from 'react';
import { View, Text, ScrollView } from '@tarojs/components';
import Taro from '@tarojs/taro';
import { marketingService, productService } from '@/services';
import type { Product, Recommendation } from '@/types/api';
import Banner from '@/components/Banner';
import ProductCard from '@/components/ProductCard';

const CATS: Array<{ name: string; icon: string; bg: string }> = [
  { name: '全部', icon: '🛍', bg: '#1677ff' },
  { name: '服饰', icon: '👕', bg: '#fa8c16' },
  { name: '美妆', icon: '💄', bg: '#ff4d4f' },
  { name: '数码', icon: '📱', bg: '#52c41a' },
  { name: '家居', icon: '🏠', bg: '#722ed1' },
  { name: '运动', icon: '⚽', bg: '#13c2c2' },
];

export default function Index() {
  const [hot, setHot] = React.useState<Recommendation[]>([]);
  const [loading, setLoading] = React.useState(false);
  const [activeCat, setActiveCat] = React.useState('全部');
  const [products, setProducts] = React.useState<Product[]>([]);

  React.useEffect(() => {
    setLoading(true);
    Promise.all([
      marketingService.hot({ count: 10 }),
      productService.list({ page: 1, pageSize: 20, status: 'on_sale' }),
    ])
      .then(([h, p]) => {
        setHot(h.products ?? []);
        setProducts(p.products ?? []);
      })
      .finally(() => setLoading(false));
  }, []);

  const onTapProduct = (id: string) => {
    Taro.navigateTo({ url: `/pages/product-detail/index?id=${id}` });
  };

  return (
    <View className="container">
      {/* Hero Banner */}
      <Banner
        title="🔥 618 限时特惠"
        sub="全场满 299 减 30，会员再 9 折"
        deco="🛍"
        onClick={() => Taro.navigateTo({ url: '/pages/products/index' })}
      />

      {/* 类目横滑 */}
      <ScrollView scrollX enhanced showScrollbar={false} className="cats">
        {CATS.map((c) => (
          <View
            key={c.name}
            className={`cats__item ${activeCat === c.name ? 'cats__item--active' : ''}`}
            onClick={() => setActiveCat(c.name)}
          >
            <View className="cats__icon" style={{ background: c.bg }}>{c.icon}</View>
            <Text className="cats__name">{c.name}</Text>
          </View>
        ))}
      </ScrollView>

      {/* 热门推荐 */}
      <View className="row-between mb-12">
        <Text className="title-h2">热门推荐</Text>
        <Text className="muted" onClick={() => Taro.navigateTo({ url: '/pages/products/index' })}>
          查看更多 ›
        </Text>
      </View>

      {loading ? (
        <View className="empty">加载中...</View>
      ) : hot.length === 0 ? (
        <View className="empty">暂无推荐</View>
      ) : (
        hot.map((r) => (
          <ProductCard
            key={r.productId}
            product={{
              id: r.productId,
              name: r.productName ?? `商品 #${r.productId}`,
              category: '热门',
              price: r.score,
              stock: '0',
            }}
            onClick={() => onTapProduct(r.productId)}
          />
        ))
      )}

      {/* 全部商品 */}
      <View className="row-between mb-12 mt-24">
        <Text className="title-h2">精选好物</Text>
        <Text className="muted">{products.length} 件</Text>
      </View>
      {products.map((p) => (
        <ProductCard key={p.id} product={p} onClick={() => onTapProduct(p.id)} />
      ))}

      {products.length === 0 && !loading && (
        <View className="empty">暂无商品</View>
      )}
    </View>
  );
}
