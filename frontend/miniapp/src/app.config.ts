// 阶段 6-2：Taro app 全局配置
// 页面路由表 + 窗口样式

export default defineAppConfig({
  pages: [
    'pages/login/index',
    'pages/index/index',
    'pages/products/index',
    'pages/product-detail/index',
    'pages/orders/index',
    'pages/order-detail/index',
    'pages/share/index',
    'pages/wallet/index',
    'pages/profile/index',
  ],
  window: {
    backgroundTextStyle: 'light',
    navigationBarBackgroundColor: '#ffffff',
    navigationBarTitleText: 'Share Shop',
    navigationBarTextStyle: 'black',
    backgroundColor: '#f6f6f6',
  },
  requiredPrivateInfos: ['getLocation'],
  permission: {
    'scope.userLocation': {
      desc: '用于推荐附近商品',
    },
  },
});
