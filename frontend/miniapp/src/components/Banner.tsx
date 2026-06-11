// Banner —— 顶部 Hero 占位
//
// 实际接入：图片 url、跳转链接、3D 立体装饰
// 当前：纯 CSS 渐变 + 大字 + 装饰字符

import { View, Text } from '@tarojs/components';

export interface BannerProps {
  title: string;
  sub?: string;
  /** 大字符号（emoji 或单字），用于右侧半透明装饰 */
  deco?: string;
  onClick?: () => void;
}

export default function Banner({ title, sub, deco = '🔥', onClick }: BannerProps) {
  return (
    <View className="banner" onClick={onClick}>
      <View>
        <Text className="banner__title">{title}</Text>
        {sub ? <View><Text className="banner__sub">{sub}</Text></View> : null}
      </View>
      <Text className="banner__deco">{deco}</Text>
    </View>
  );
}
