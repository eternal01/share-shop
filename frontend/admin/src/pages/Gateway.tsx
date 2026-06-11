// 阶段 6-1：admin Gateway 调试页
//
// 给运维 / 排障用：直接通过 gateway 的 Route RPC 模拟一个 HTTP 请求，
// 看它落到哪个下游服务、headers 怎么改写。
// 现阶段只读，写操作（添加/删除路由）需要走 DB，本页不暴露。

import React from 'react';
import {
  Card,
  Form,
  Input,
  Select,
  Button,
  Space,
  Alert,
  Descriptions,
} from 'antd';
import { ApiOutlined } from '@ant-design/icons';
import { gatewayApi } from '@/services';
import type { RouteReply } from '@/types/api';

interface FormShape {
  path: string;
  method: string;
  body?: string;
  headers?: string; // 一行一个 key: value
}

export default function Gateway() {
  const [form] = Form.useForm<FormShape>();
  const [resp, setResp] = React.useState<RouteReply | null>(null);
  const [err, setErr] = React.useState<string | null>(null);
  const [loading, setLoading] = React.useState(false);

  const onSubmit = async () => {
    const v = await form.validateFields();
    const headers: Record<string, string> = {};
    if (v.headers) {
      for (const line of v.headers.split(/\r?\n/)) {
        const idx = line.indexOf(':');
        if (idx > 0) headers[line.slice(0, idx).trim()] = line.slice(idx + 1).trim();
      }
    }
    setLoading(true);
    setErr(null);
    try {
      const { data } = await gatewayApi.route({
        path: v.path,
        method: v.method,
        body: v.body,
        headers,
      });
      setResp(data);
    } catch (e) {
      setErr(String(e));
      setResp(null);
    } finally {
      setLoading(false);
    }
  };

  return (
    <Space direction="vertical" size={12} style={{ width: '100%' }}>
      <Card size="small" title={<><ApiOutlined /> Gateway 路由调试</>}>
        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 12 }}
          message="当前为 mock 模式"
          description="gateway-service.Route 后端尚未接入真实转发，本页用于联调 / 排障占位；接入真路由后此提示会消失。"
        />
        <Form<FormShape>
          form={form}
          layout="vertical"
          initialValues={{ method: 'GET', path: '/api/v1/products/1' }}
        >
          <Space wrap>
            <Form.Item label="Method" name="method" style={{ width: 110 }}>
              <Select
                options={['GET', 'POST', 'PUT', 'DELETE', 'PATCH'].map((m) => ({
                  value: m,
                  label: m,
                }))}
              />
            </Form.Item>
            <Form.Item
              label="Path"
              name="path"
              rules={[{ required: true, message: '请填写请求路径' }]}
              style={{ width: 360 }}
            >
              <Input placeholder="/api/v1/products/1" />
            </Form.Item>
            <Form.Item label="Body" name="body" style={{ width: 360 }}>
              <Input.TextArea rows={2} placeholder='{"key":"value"}' />
            </Form.Item>
            <Form.Item
              label="Headers（一行一个 key: value）"
              name="headers"
              style={{ width: 480 }}
            >
              <Input.TextArea
                rows={2}
                placeholder={'Authorization: Bearer xxx\nX-Trace-Id: abc123'}
              />
            </Form.Item>
          </Space>
          <Form.Item>
            <Button type="primary" onClick={onSubmit} loading={loading}>
              发送
            </Button>
          </Form.Item>
        </Form>
      </Card>

      {err && <Alert type="error" message={err} showIcon />}

      {resp && (
        <Card size="small" title="响应">
          <Descriptions column={1} bordered size="small">
            <Descriptions.Item label="Status">{resp.status ?? '-'}</Descriptions.Item>
            <Descriptions.Item label="Body (base64)">
              <pre style={{ margin: 0, whiteSpace: 'pre-wrap' }}>{resp.body ?? ''}</pre>
            </Descriptions.Item>
            <Descriptions.Item label="Headers">
              <pre style={{ margin: 0, whiteSpace: 'pre-wrap' }}>
                {JSON.stringify(resp.headers ?? {}, null, 2)}
              </pre>
            </Descriptions.Item>
          </Descriptions>
        </Card>
      )}
    </Space>
  );
}
