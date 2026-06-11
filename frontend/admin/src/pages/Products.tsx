// 阶段 6-1：admin 商品管理
//
// 列表 + 关键字 + 状态过滤；新建/编辑用 Modal；库存预占/释放单独抽屉。

import React from 'react';
import {
  Card,
  Table,
  Input,
  Button,
  Space,
  Tag,
  Modal,
  Form,
  InputNumber,
  Select,
  Popconfirm,
  message,
} from 'antd';
import { SearchOutlined, ReloadOutlined, PlusOutlined } from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import { productApi } from '@/services';
import type { CreateProductRequest, Product, UpdateProductRequest } from '@/types/api';

interface FormShape {
  merchantId?: string;
  name?: string;
  category?: string;
  sku?: string;
  price?: number;
  stock?: number;
}

const STATUS_OPTIONS = [
  { value: '', label: '全部' },
  { value: 'on_sale', label: '在售' },
  { value: 'off_sale', label: '下架' },
];

export default function Products() {
  const [keyword, setKeyword] = React.useState('');
  const [status, setStatus] = React.useState('');
  const [page, setPage] = React.useState(1);
  const [pageSize, setPageSize] = React.useState(20);
  const [data, setData] = React.useState<Product[]>([]);
  const [total, setTotal] = React.useState(0);
  const [loading, setLoading] = React.useState(false);

  const [createOpen, setCreateOpen] = React.useState(false);
  const [editTarget, setEditTarget] = React.useState<Product | null>(null);
  const [createForm] = Form.useForm<FormShape>();
  const [editForm] = Form.useForm<FormShape>();

  const load = React.useCallback(async () => {
    setLoading(true);
    try {
      const { data: reply } = await productApi.list({
        keyword,
        status: status || undefined,
        page,
        pageSize,
      });
      setData(reply.products ?? []);
      setTotal(Number(reply.total ?? 0));
    } finally {
      setLoading(false);
    }
  }, [keyword, status, page, pageSize]);

  React.useEffect(() => {
    load();
  }, [load]);

  const onCreate = async () => {
    const v = await createForm.validateFields();
    const body: CreateProductRequest = {
      merchantId: v.merchantId,
      name: v.name,
      category: v.category,
      sku: v.sku,
      price: v.price != null ? String(v.price) : undefined,
      stock: v.stock != null ? String(v.stock) : undefined,
    };
    await productApi.create(body);
    message.success('创建成功');
    setCreateOpen(false);
    createForm.resetFields();
    load();
  };

  const onEdit = async () => {
    if (!editTarget) return;
    const v = await editForm.validateFields();
    const body: UpdateProductRequest = {
      name: v.name,
      category: v.category,
      sku: v.sku,
      price: v.price != null ? String(v.price) : undefined,
      stock: v.stock != null ? String(v.stock) : undefined,
    };
    await productApi.update(editTarget.id, body);
    message.success('更新成功');
    setEditTarget(null);
    load();
  };

  const onDelete = async (p: Product) => {
    await productApi.remove(p.id);
    message.success('已删除');
    load();
  };

  const columns: ColumnsType<Product> = [
    { title: 'ID', dataIndex: 'id', width: 80 },
    { title: '名称', dataIndex: 'name', width: 200, ellipsis: true },
    { title: '类目', dataIndex: 'category', width: 120 },
    { title: 'SKU', dataIndex: 'sku', width: 140 },
    {
      title: '价格',
      dataIndex: 'price',
      width: 100,
      render: (v?: string) => (v ? `¥${(Number(v) / 100).toFixed(2)}` : '-'),
    },
    {
      title: '库存',
      dataIndex: 'stock',
      width: 100,
      render: (v?: string) => <Tag color={(Number(v) || 0) > 0 ? 'green' : 'red'}>{v ?? 0}</Tag>,
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (v?: string) => (
        <Tag color={v === 'on_sale' ? 'blue' : 'default'}>{v === 'on_sale' ? '在售' : '下架'}</Tag>
      ),
    },
    {
      title: '操作',
      width: 220,
      fixed: 'right',
      render: (_, p) => (
        <Space>
          <Button
            size="small"
            onClick={() => {
              setEditTarget(p);
              editForm.setFieldsValue({
                merchantId: p.merchantId,
                name: p.name,
                category: p.category,
                sku: p.sku,
                price: p.price ? Number(p.price) / 100 : undefined,
                stock: p.stock ? Number(p.stock) : undefined,
              });
            }}
          >
            编辑
          </Button>
          <Popconfirm title="确定删除该商品？" onConfirm={() => onDelete(p)}>
            <Button size="small" danger>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <Card
      title="商品管理"
      extra={
        <Space>
          <Input
            allowClear
            placeholder="商品名/SKU"
            value={keyword}
            onChange={(e) => setKeyword(e.target.value)}
            onPressEnter={() => {
              setPage(1);
              load();
            }}
            style={{ width: 200 }}
            prefix={<SearchOutlined />}
          />
          <Select
            value={status}
            onChange={(v) => {
              setStatus(v);
              setPage(1);
            }}
            options={STATUS_OPTIONS}
            style={{ width: 110 }}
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
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              createForm.resetFields();
              setCreateOpen(true);
            }}
          >
            新建
          </Button>
        </Space>
      }
    >
      <Table<Product>
        rowKey="id"
        size="small"
        loading={loading}
        columns={columns}
        dataSource={data}
        scroll={{ x: 1100 }}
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

      <Modal
        title="新建商品"
        open={createOpen}
        onCancel={() => setCreateOpen(false)}
        onOk={onCreate}
        okText="提交"
        destroyOnClose
      >
        <Form<FormShape> form={createForm} layout="vertical">
          <Form.Item label="商户 ID" name="merchantId">
            <Input />
          </Form.Item>
          <Form.Item label="商品名" name="name" rules={[{ required: true, message: '请填写商品名' }]}>
            <Input />
          </Form.Item>
          <Form.Item label="类目" name="category">
            <Input />
          </Form.Item>
          <Form.Item label="SKU" name="sku">
            <Input />
          </Form.Item>
          <Form.Item label="价格（元）" name="price">
            <InputNumber min={0} precision={2} step={0.01} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item label="库存" name="stock">
            <InputNumber min={0} precision={0} style={{ width: '100%' }} />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={editTarget ? `编辑商品 #${editTarget.id}` : '编辑商品'}
        open={Boolean(editTarget)}
        onCancel={() => setEditTarget(null)}
        onOk={onEdit}
        okText="保存"
        destroyOnClose
      >
        <Form<FormShape> form={editForm} layout="vertical">
          <Form.Item label="商品名" name="name">
            <Input />
          </Form.Item>
          <Form.Item label="类目" name="category">
            <Input />
          </Form.Item>
          <Form.Item label="SKU" name="sku">
            <Input />
          </Form.Item>
          <Form.Item label="价格（元）" name="price">
            <InputNumber min={0} precision={2} step={0.01} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item label="库存" name="stock">
            <InputNumber min={0} precision={0} style={{ width: '100%' }} />
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  );
}
