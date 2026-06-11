// Dashboard —— go-admin 风格
//
// 布局：顶部 4 个 StatCard → 趋势柱图（7 天订单） → 双列（左：近期订单，右：推荐 TOP 10）

import React from 'react';
import { Card, Col, Row, Table, List, Tag, Spin, Alert, Space } from 'antd';
import {
  UserOutlined,
  ShoppingOutlined,
  FileTextOutlined,
  TeamOutlined,
  FireOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import { userApi, productApi, orderApi, marketingApi } from '@/services';
import type { Order, HotReply, Recommendation } from '@/types/api';
import StatCard from '@/components/StatCard';
import Trend from '@/components/Trend';

interface Snapshot {
  userTotal: number;
  productTotal: number;
  orderTotal: number;
  hot: HotReply | null;
  recentOrders: Order[];
}

const STATUS_COLOR: Record<string, string> = {
  created: 'default',
  paid: 'green',
  shipped: 'blue',
  completed: 'purple',
  canceled: 'red',
};

const STATUS_NAME: Record<string, string> = {
  created: '待支付',
  paid: '已支付',
  shipped: '已发货',
  completed: '已完成',
  canceled: '已取消',
};

// 7 天假数据 — 真实环境由后端 /api/v1/admin/stats/trend 返回
function mockTrend(): Array<{ label: string; value: number }> {
  const days = ['周一', '周二', '周三', '周四', '周五', '周六', '周日'];
  const base = [12, 18, 9, 24, 31, 27, 35];
  return days.map((label, i) => ({ label, value: base[i] }));
}

export default function Dashboard() {
  const [data, setData] = React.useState<Snapshot | null>(null);
  const [err, setErr] = React.useState<string | null>(null);

  React.useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const [u, p, o, h, recent] = await Promise.allSettled([
          userApi.list({ page: 1, pageSize: 1 }),
          productApi.list({ page: 1, pageSize: 1 }),
          orderApi.list({ page: 1, pageSize: 1 }),
          marketingApi.hot({ count: 10 }),
          orderApi.list({ page: 1, pageSize: 6 }),
        ]);
        if (cancelled) return;
        const numTotal = (r: PromiseSettledResult<{ data: { total?: string } }>): number => {
          if (r.status !== 'fulfilled') return 0;
          return Number(r.value.data?.total ?? 0);
        };
        setData({
          userTotal: numTotal(u),
          productTotal: numTotal(p),
          orderTotal: numTotal(o),
          hot: h.status === 'fulfilled' ? h.value.data : null,
          recentOrders: recent.status === 'fulfilled' ? recent.value.data.orders ?? [] : [],
        });
      } catch (e) {
        if (!cancelled) setErr(String(e));
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  if (err) return <Alert type="error" message={err} />;
  if (!data) return <Spin />;

  const trend = mockTrend();
  const totalTrend = trend.reduce((s, d) => s + d.value, 0);

  const orderColumns: ColumnsType<Order> = [
    { title: '订单', dataIndex: 'id', width: 80 },
    { title: '用户', dataIndex: 'userId', width: 80 },
    {
      title: '状态',
      dataIndex: 'status',
      width: 80,
      render: (v: string) => <Tag color={STATUS_COLOR[v] ?? 'default'}>{STATUS_NAME[v] ?? v}</Tag>,
    },
    {
      title: '实付',
      dataIndex: 'payAmount',
      width: 100,
      render: (v: string) => `¥${(Number(v) / 100).toFixed(2)}`,
    },
  ];

  return (
    <Space direction="vertical" size={12} style={{ width: '100%' }}>
      {/* 4 个统计卡 */}
      <Row gutter={12}>
        <Col span={6}>
          <StatCard label="用户总数" value={data.userTotal} prefix={<UserOutlined />} tone="blue" />
        </Col>
        <Col span={6}>
          <StatCard label="商品总数" value={data.productTotal} prefix={<ShoppingOutlined />} tone="green" />
        </Col>
        <Col span={6}>
          <StatCard label="订单总数" value={data.orderTotal} prefix={<FileTextOutlined />} tone="orange" />
        </Col>
        <Col span={6}>
          <StatCard label="分销用户" value={data.userTotal} prefix={<TeamOutlined />} tone="purple" extra="覆盖三级链路" />
        </Col>
      </Row>

      {/* 趋势柱图 */}
      <Card
        title="近 7 天订单趋势"
        size="small"
        extra={<span style={{ color: '#999', fontSize: 12 }}>共 {totalTrend} 单</span>}
      >
        <Trend data={trend} />
      </Card>

      {/* 双列：近期订单 / 推荐 TOP 10 */}
      <Row gutter={12}>
        <Col span={14}>
          <Card title="近期订单" size="small">
            <Table<Order>
              rowKey="id"
              size="small"
              columns={orderColumns}
              dataSource={data.recentOrders}
              pagination={false}
              locale={{ emptyText: '暂无订单' }}
            />
          </Card>
        </Col>
        <Col span={10}>
          <Card
            title={
              <span>
                <FireOutlined style={{ color: '#fa8c16' }} /> 推荐 TOP 10
              </span>
            }
            size="small"
          >
            <List
              size="small"
              dataSource={data.hot?.products ?? []}
              renderItem={(item: Recommendation, i) => (
                <List.Item>
                  <List.Item.Meta
                    avatar={
                      <span
                        style={{
                          display: 'inline-block',
                          width: 22,
                          height: 22,
                          textAlign: 'center',
                          lineHeight: '22px',
                          background: i < 3 ? '#fa8c16' : '#e6f4ff',
                          color: i < 3 ? '#fff' : '#1677ff',
                          borderRadius: 2,
                          fontSize: 12,
                          fontWeight: 500,
                        }}
                      >
                        {i + 1}
                      </span>
                    }
                    title={item.productName || `商品 #${item.productId}`}
                    description={item.reason || '系统推荐'}
                  />
                  <Tag color="orange">score {item.score ?? '-'}</Tag>
                </List.Item>
              )}
              locale={{ emptyText: '暂无数据' }}
            />
          </Card>
        </Col>
      </Row>
    </Space>
  );
}
