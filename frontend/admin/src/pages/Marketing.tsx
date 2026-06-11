// 阶段 6-1：admin 热门推荐预览
//
// 直接调 marketing.hot 拿当前推荐列表，运营预览用。
// 现阶段没有推荐运营后台，只能"看"；后续可加写接口。

import React from 'react';
import { Card, Input, Button, Space, Table, Tag } from 'antd';
import { ReloadOutlined, FireOutlined } from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import { marketingApi } from '@/services';
import type { Recommendation } from '@/types/api';

export default function Marketing() {
  const [userId, setUserId] = React.useState('');
  const [count, setCount] = React.useState(20);
  const [data, setData] = React.useState<Recommendation[]>([]);
  const [loading, setLoading] = React.useState(false);

  const load = React.useCallback(async () => {
    setLoading(true);
    try {
      const { data: reply } = await marketingApi.hot({
        userId: userId || undefined,
        count,
      });
      setData(reply.products ?? []);
    } finally {
      setLoading(false);
    }
  }, [userId, count]);

  React.useEffect(() => {
    load();
  }, [load]);

  const columns: ColumnsType<Recommendation> = [
    { title: '排名', key: 'rank', width: 80, render: (_v, _r, i) => <Tag color="orange">#{i + 1}</Tag> },
    { title: '商品 ID', dataIndex: 'productId', width: 120 },
    { title: '商品名', dataIndex: 'productName' },
    {
      title: 'Score',
      dataIndex: 'score',
      width: 100,
      render: (v?: string) => <Tag color="volcano">{v ?? '-'}</Tag>,
    },
    { title: '推荐理由', dataIndex: 'reason' },
  ];

  return (
    <Card
      title={<><FireOutlined /> 热门推荐</>}
      extra={
        <Space>
          <Input
            allowClear
            placeholder="用户 ID（可选）"
            value={userId}
            onChange={(e) => setUserId(e.target.value)}
            style={{ width: 200 }}
          />
          <Input
            type="number"
            placeholder="数量"
            value={count}
            onChange={(e) => setCount(Number(e.target.value) || 20)}
            style={{ width: 100 }}
          />
          <Button icon={<ReloadOutlined />} onClick={load}>
            刷新
          </Button>
        </Space>
      }
    >
      <Table<Recommendation>
        rowKey="productId"
        size="small"
        loading={loading}
        columns={columns}
        dataSource={data}
        pagination={false}
        locale={{ emptyText: '暂无推荐' }}
      />
    </Card>
  );
}
