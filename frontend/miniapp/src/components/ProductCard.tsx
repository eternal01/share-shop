// ProductCard —— 得物简化版行式商品卡
//
// 布局：左 200rpx 灰底占位 + 右标题/副标题/价格/库存
// 用法：
//   <ProductCard product={p} onClick={() => ...} />

import { View, Text } from '@tarojs/components';
import type { Product } from '@/types/api';

const fmtPrice = (v?: string) => (v ? `¥${(Number(v) / 100).toFixed(2)}` : '-');

export interface ProductCardProps {
  product: Product;
  onClick?: () => void;
}

export default function ProductCard({ product, onClick }: ProductCardProps) {
  const cover = (product.name ?? '?').slice(0, 2).toUpperCase();
  return (
    <View className="product-row" onClick={onClick}>
      <View className="product-row__cover">{cover}</View>
      <View className="product-row__body">
        <View>
          <View className="product-row__title">{product.name ?? `商品 #${product.id}`}</View>
          <View className="product-row__sub">
            {product.category ?? '-'} · SKU {product.sku ?? '-'}
          </View>
        </View>
        <View className="product-row__bottom">
          <Text className="product-row__price">
            <Text className="product-row__price--small">¥</Text>
            {fmtPrice(product.price).replace('¥', '')}
          </Text>
          {product.stock ? (
            <Text className="product-row__stock">库存 {product.stock}</Text>
          ) : null}
        </View>
      </View>
    </View>
  );
}
