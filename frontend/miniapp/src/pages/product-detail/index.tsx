// 商品详情 —— 顶部大图占位 + 标题 + 价 + 数量 + 双按钮（粘性底栏）

import React from 'react';
import { View, Text, Button } from '@tarojs/components';
import Taro from '@tarojs/taro';
import { productService, orderService, shareService } from '@/services';
import type { Product } from '@/types/api';
import { AuthStore } from '@/stores/auth';
import PriceTag from '@/components/PriceTag';

export default function ProductDetail() {
  const pendingOrderKey = React.useRef('');
  const [product, setProduct] = React.useState<Product | null>(null);
  const [qty, setQty] = React.useState(1);
  const [busy, setBusy] = React.useState(false);

  const params = Taro.getCurrentInstance().router?.params ?? {};
  const productId = params.id ?? '';
  const shareToken = params.shareToken;

  React.useEffect(() => {
    if (!productId) return;
    productService.get(productId).then(setProduct).catch(() => setProduct(null));
  }, [productId]);

  const ensureLogin = (): boolean => {
    if (!AuthStore.isLoggedIn()) {
      Taro.navigateTo({ url: '/pages/login/index' });
      return false;
    }
    return true;
  };

  const onBuy = async () => {
    if (!product) return;
    if (!ensureLogin()) return;
    setBusy(true);
    try {
      const unitPrice = product.price ?? '0';
      const total = String(Number(unitPrice) * qty);
      if (!pendingOrderKey.current) {
        pendingOrderKey.current = `${Date.now()}-${Math.random().toString(36).slice(2)}`;
      }
      const order = await orderService.create({
        userId: AuthStore.getUserId(),
        items: [{ productId: product.id, quantity: qty, unitPrice }],
        totalAmount: total,
        payAmount: total,
        shareToken,
      }, pendingOrderKey.current);
      pendingOrderKey.current = '';
      Taro.showToast({ title: '订单已创建', icon: 'success' });
      setTimeout(() => Taro.navigateTo({ url: `/pages/order-detail/index?id=${order.id}` }), 600);
    } catch {
      // http 拦截器已 toast
    } finally {
      setBusy(false);
    }
  };

  const onShare = async () => {
    if (!product) return;
    if (!ensureLogin()) return;
    setBusy(true);
    try {
      const s = await shareService.create({
        userId: AuthStore.getUserId(),
        productId: product.id,
        channel: 'wechat',
      });
      Taro.setClipboardData({
        data: s.shareToken,
        success: () => Taro.showToast({ title: '推广 token 已复制', icon: 'success' }),
      });
    } catch {
      // ignore
    } finally {
      setBusy(false);
    }
  };

  return (
    <View style={{ paddingBottom: '180rpx' }}>
      {/* 大图占位 */}
      <View className="product-hero">
        <Text style={{ fontSize: '160rpx' }}>{(product?.name ?? '?').slice(0, 2).toUpperCase()}</Text>
      </View>

      {/* 主信息 */}
      <View className="card">
        <Text className="title-h1">{product?.name ?? '加载中...'}</Text>
        <View className="mt-12"><Text className="muted">类目 {product?.category ?? '-'} · SKU {product?.sku ?? '-'}</Text></View>
        <View className="mt-24">
          <PriceTag price={product?.price ?? '0'} sold={product?.stock ? Number(product.stock) : 0} />
        </View>
        {shareToken ? (
          <View className="mt-12">
            <Text className="tag tag-warn">来自推广链接</Text>
            <Text className="muted" style={{ marginLeft: '12rpx' }}>本订单将自动触发分销分佣</Text>
          </View>
        ) : null}
      </View>

      {/* 数量选择 */}
      <View className="card row-between">
        <Text className="title-h3">购买数量</Text>
        <View className="row">
          <View
            className="tag"
            style={{ padding: '8rpx 24rpx', fontSize: '28rpx' }}
            onClick={() => setQty((q) => Math.max(1, q - 1))}
          >
            −
          </View>
          <Text style={{ margin: '0 32rpx', fontSize: '32rpx', fontWeight: 500 }}>{qty}</Text>
          <View
            className="tag"
            style={{ padding: '8rpx 24rpx', fontSize: '28rpx' }}
            onClick={() => setQty((q) => q + 1)}
          >
            +
          </View>
        </View>
      </View>

      {/* 库存说明 */}
      <View className="card">
        <View className="row-between">
          <Text className="muted">库存</Text>
          <Text style={{ fontWeight: 500 }}>{product?.stock ?? 0} 件</Text>
        </View>
        <View className="row-between mt-12">
          <Text className="muted">发货</Text>
          <Text style={{ fontWeight: 500 }}>48 小时内</Text>
        </View>
        <View className="row-between mt-12">
          <Text className="muted">售后</Text>
          <Text style={{ fontWeight: 500 }}>7 天无理由退换</Text>
        </View>
      </View>

      {/* 粘性底栏 */}
      <View className="footer-bar">
        <View className="footer-bar__btn">
          <Button onClick={onShare} loading={busy} disabled={!product}>
            分享赚佣
          </Button>
        </View>
        <View className="footer-bar__btn">
          <Button
            type="primary"
            onClick={onBuy}
            loading={busy}
            disabled={!product}
            style={{ background: '#ff4d4f', border: 'none' }}
          >
            立即购买
          </Button>
        </View>
      </View>
    </View>
  );
}
