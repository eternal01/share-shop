// 阶段 6-1：admin 订单管理
//
// 列表 + 用户过滤 + 状态 tag；可看详情、可取消。

import React from 'react';
import {
  Card,
  Table,
  Input,
  Button,
  Space,
  Tag,
  Drawer,
  Descriptions,
  Popconfirm,
  message,
} from 'antd';
import { ReloadOutlined, EyeOutlined } from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import { orderApi } from '@/services';
import type { Order } from '@/types/api';

const STATUS_COLOR: Record<string, string> = {
  created: 'default',
  paid: 'green',
  shipped: 'blue',
  completed: 'purple',
  canceled: 'red',
};

export default function Orders() {
  const [userId, setUserId] = React.useState('');
  const [page, setPage] = React.useState(1);
  const [pageSize, setPageSize] = React.useState(20);
  const [data, setData] = React.useState<Order[]>([]);
  const [total, setTotal] = React.useState(0);
  const [loading, setLoading] = React.useState(false);
  const [detail, setDetail] = React.useState<Order | null>(null);

  const load = React.useCallback(async () => {
    setLoading(true);
    try {
      const { data: reply } = await orderApi.list({
        userId: userId || undefined,
        page,
        pageSize,
      });
      setData(reply.orders ?? []);
      setTotal(Number(reply.total ?? 0));
    } finally {
      setLoading(false);
    }
  }, [userId, page, pageSize]);

  React.useEffect(() => {
    load();
  }, [load]);

  const onCancel = async (o: Order) => {
    await orderApi.cancel(o.id);
    message.success('已取消');
    load();
  };

  const columns: ColumnsType<Order> = [
    { title: '订单 ID', dataIndex: 'id', width: 100 },
    { title: '用户 ID', dataIndex: 'userId', width: 100 },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (v: string) => <Tag color={STATUS_COLOR[v] ?? 'default'}>{v}</Tag>,
    },
    {
      title: '总金额',
      dataIndex: 'totalAmount',
      width: 120,
      render: (v: string) => `¥${(Number(v) / 100).toFixed(2)}`,
    },
    {
      title: '实付',
      dataIndex: 'payAmount',
      width: 120,
      render: (v: string) => `¥${(Number(v) / 100).toFixed(2)}`,
    },
    { title: 'Share Token', dataIndex: 'shareToken', ellipsis: true },
    {
      title: '操作',
      width: 200,
      fixed: 'right',
      render: (_, o) => (
        <Space>
          <Button size="small" icon={<EyeOutlined />} onClick={() => setDetail(o)}>
            详情
          </Button>
          {o.status === 'created' && (
            <Popconfirm title="确定取消该订单？" onConfirm={() => onCancel(o)}>
              <Button size="small" danger>
                取消
              </Button>
            </Popconfirm>
          )}
        </Space>
      ),
    },
  ];

  return (
    <Card
      title="订单管理"
      extra={
        <Space>
          <Input
            allowClear
            placeholder="用户 ID"
            value={userId}
            onChange={(e) => setUserId(e.target.value)}
            onPressEnter={() => {
              setPage(1);
              load();
            }}
            style={{ width: 200 }}
          />
          <Button
            icon={<ReloadOutlined />}
            onClick={() => {
              setPage(1);
              load();
            }}
          >
            搜索
          </Button>
        </Space>
      }
    >
      <Table<Order>
        rowKey="id"
        size="small"
        loading={loading}
        columns={columns}
        dataSource={data}
        scroll={{ x: 1000 }}
        pagination={{
          current: page,
          pageSize,
          total,
          showSizeChanger: true,
          size: 'small',
          onChange: (p, ps) => {
            setPage(p);
            setPageSize(ps);
          },
        }}
      />

      <Drawer
        title={detail ? `订单 #${detail.id}` : '订单详情'}
        open={Boolean(detail)}
        onClose={() => setDetail(null)}
        width={520}
      >
        {detail && (
          <>
            <Descriptions column={1} bordered size="small">
              <Descriptions.Item label="订单 ID">{detail.id}</Descriptions.Item>
              <Descriptions.Item label="用户 ID">{detail.userId}</Descriptions.Item>
              <Descriptions.Item label="状态">
                <Tag color={STATUS_COLOR[detail.status] ?? 'default'}>{detail.status}</Tag>
              </Descriptions.Item>
              <Descriptions.Item label="总金额">
                ¥{(Number(detail.totalAmount) / 100).toFixed(2)}
              </Descriptions.Item>
              <Descriptions.Item label="实付">
                ¥{(Number(detail.payAmount) / 100).toFixed(2)}
              </Descriptions.Item>
              <Descriptions.Item label="Share Token">{detail.shareToken ?? '-'}</Descriptions.Item>
              <Descriptions.Item label="创建时间">
                {detail.createdAt ? new Date(Number(detail.createdAt) * 1000).toLocaleString() : '-'}
              </Descriptions.Item>
            </Descriptions>

            <h4 style={{ marginTop: 24 }}>商品明细</h4>
            <Table
              size="small"
              rowKey={(r) => `${r.productId}-${r.unitPrice}`}
              pagination={false}
              dataSource={detail.items ?? []}
              columns={[
                { title: '商品 ID', dataIndex: 'productId', width: 120 },
                { title: '数量', dataIndex: 'quantity', width: 80 },
                {
                  title: '单价',
                  dataIndex: 'unitPrice',
                  render: (v: string) => `¥${(Number(v) / 100).toFixed(2)}`,
                },
              ]}
            />
          </>
        )}
      </Drawer>
    </Card>
  );
}
