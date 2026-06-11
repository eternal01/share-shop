// 阶段 6-1：admin 分享管理
//
// 后端只有 CreateShare + ResolveShare 两个 RPC，没有 List；本页面提供
// "创建分享" + "按 token 解析" 两个常用入口。
// 实际运营场景里，分销推广页直接走 share-service.CreateShare 生成 token。

import React from 'react';
import { Card, Form, Input, Button, Space, Descriptions, Alert, message } from 'antd';
import { LinkOutlined, ThunderboltOutlined } from '@ant-design/icons';
import { shareApi } from '@/services';
import type { CreateShareRequest, Share } from '@/types/api';

interface CreateShape {
  userId: string;
  productId: string;
  channel?: string;
}

interface ResolveShape {
  shareToken: string;
}

export default function Shares() {
  const [createForm] = Form.useForm<CreateShape>();
  const [resolveForm] = Form.useForm<ResolveShape>();
  const [created, setCreated] = React.useState<Share | null>(null);
  const [resolved, setResolved] = React.useState<Share | null>(null);
  const [resolving, setResolving] = React.useState(false);

  const onCreate = async () => {
    const v = await createForm.validateFields();
    const body: CreateShareRequest = {
      userId: v.userId,
      productId: v.productId,
      channel: v.channel,
    };
    const { data } = await shareApi.create(body);
    setCreated(data);
    message.success('分享已创建');
  };

  const onResolve = async () => {
    const v = await resolveForm.validateFields();
    setResolving(true);
    try {
      const { data } = await shareApi.resolve(v.shareToken);
      setResolved(data);
    } catch {
      setResolved(null);
    } finally {
      setResolving(false);
    }
  };

  return (
    <Space direction="vertical" size={16} style={{ width: '100%' }}>
      <Card title="创建分享链接">
        <Form<CreateShape>
          form={createForm}
          layout="inline"
          initialValues={{ channel: 'wechat' }}
        >
          <Form.Item
            label="用户 ID"
            name="userId"
            rules={[{ required: true, message: '请填写分享者用户 ID' }]}
          >
            <Input style={{ width: 180 }} placeholder="推广人 user_id" />
          </Form.Item>
          <Form.Item
            label="商品 ID"
            name="productId"
            rules={[{ required: true, message: '请填写商品 ID' }]}
          >
            <Input style={{ width: 180 }} placeholder="被推广商品 product_id" />
          </Form.Item>
          <Form.Item label="渠道" name="channel">
            <Input style={{ width: 140 }} placeholder="wechat / link" />
          </Form.Item>
          <Form.Item>
            <Button type="primary" icon={<ThunderboltOutlined />} onClick={onCreate}>
              生成
            </Button>
          </Form.Item>
        </Form>

        {created && (
          <Alert
            style={{ marginTop: 16 }}
            type="success"
            showIcon
            message={
              <Space>
                <LinkOutlined />
                Share Token:&nbsp;
                <code>{created.shareToken}</code>
              </Space>
            }
            description={
              <Descriptions column={2} size="small" style={{ marginTop: 8 }}>
                <Descriptions.Item label="ID">{created.id}</Descriptions.Item>
                <Descriptions.Item label="渠道">{created.channel}</Descriptions.Item>
                <Descriptions.Item label="用户">{created.userId}</Descriptions.Item>
                <Descriptions.Item label="商品">{created.productId}</Descriptions.Item>
              </Descriptions>
            }
          />
        )}
      </Card>

      <Card title="按 Token 解析分享">
        <Form<ResolveShape> form={resolveForm} layout="inline">
          <Form.Item
            label="Share Token"
            name="shareToken"
            rules={[{ required: true, message: '请粘贴 share token' }]}
          >
            <Input style={{ width: 360 }} placeholder="把分享链接里的 token 粘到这里" />
          </Form.Item>
          <Form.Item>
            <Button onClick={onResolve} loading={resolving}>
              解析
            </Button>
          </Form.Item>
        </Form>

        {resolved && (
          <Descriptions
            column={2}
            size="small"
            bordered
            style={{ marginTop: 16 }}
          >
            <Descriptions.Item label="ID">{resolved.id}</Descriptions.Item>
            <Descriptions.Item label="Share Token">{resolved.shareToken}</Descriptions.Item>
            <Descriptions.Item label="用户 ID">{resolved.userId}</Descriptions.Item>
            <Descriptions.Item label="商品 ID">{resolved.productId}</Descriptions.Item>
            <Descriptions.Item label="渠道">{resolved.channel ?? '-'}</Descriptions.Item>
            <Descriptions.Item label="过期时间">
              {resolved.expiresAt
                ? new Date(Number(resolved.expiresAt) * 1000).toLocaleString()
                : '-'}
            </Descriptions.Item>
          </Descriptions>
        )}
      </Card>
    </Space>
  );
}
