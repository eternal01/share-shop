// PriceTag —— 大字价（¥ 符号 + 数字 + 旁标）
//
// 用法：
//   <PriceTag price="9999" />

import React from 'react';
import { View, Text } from '@tarojs/components';

export interface PriceTagProps {
  /** 单位：分 */
  price: string | number;
  /** 灰底"已售 N"标签，缺省不显示 */
  sold?: number;
  /** 整行额外元素（原价/标签） */
  extra?: React.ReactNode;
  size?: 'big' | 'normal';
}

export default function PriceTag({ price, sold, extra, size = 'big' }: PriceTagProps) {
  const yuan = (Number(price) / 100).toFixed(2);
  const cls = size === 'big' ? 'price-big' : 'product-row__price';
  return (
    <View className="row" style={{ alignItems: 'baseline' }}>
      <Text className={cls}>
        <Text className={size === 'big' ? 'price-big__sym' : 'product-row__price--small'}>¥</Text>
        {yuan}
      </Text>
      {sold != null && sold > 0 ? <Text className="price-tag">已售 {sold}</Text> : null}
      {extra}
    </View>
  );
}
