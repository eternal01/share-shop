// 阶段 6-1：admin 用户管理
//
// 列表 + 关键字搜索 + 分页；抽屉查看用户分销树。

import React from 'react';
import {
  Card,
  Table,
  Input,
  Button,
  Space,
  Tag,
  Drawer,
  Tree,
  Form,
  Modal,
  Popconfirm,
  message,
} from 'antd';
import { SearchOutlined, ReloadOutlined, PlusOutlined, TeamOutlined } from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import { userApi } from '@/services';
import type { User, CreateUserRequest, DistributionNode, UpdateUserRequest } from '@/types/api';

interface FormShape {
  openid?: string;
  mobile?: string;
  nickname?: string;
  parentId?: string;
}

export default function Users() {
  const [keyword, setKeyword] = React.useState('');
  const [page, setPage] = React.useState(1);
  const [pageSize, setPageSize] = React.useState(20);
  const [data, setData] = React.useState<User[]>([]);
  const [total, setTotal] = React.useState(0);
  const [loading, setLoading] = React.useState(false);

  const [createOpen, setCreateOpen] = React.useState(false);
  const [editTarget, setEditTarget] = React.useState<User | null>(null);
  const [distOpen, setDistOpen] = React.useState(false);
  const [distTree, setDistTree] = React.useState<DistributionNode[]>([]);
  const [distUser, setDistUser] = React.useState<User | null>(null);

  const [createForm] = Form.useForm<FormShape>();
  const [editForm] = Form.useForm<FormShape>();

  const load = React.useCallback(async () => {
    setLoading(true);
    try {
      const { data: reply } = await userApi.list({ keyword, page, pageSize });
      setData(reply.users ?? []);
      setTotal(Number(reply.total ?? 0));
    } finally {
      setLoading(false);
    }
  }, [keyword, page, pageSize]);

  React.useEffect(() => {
    load();
  }, [load]);

  const openDistribution = async (u: User) => {
    setDistUser(u);
    setDistOpen(true);
    try {
      const { data: reply } = await userApi.distribution(u.id);
      setDistTree(reply.nodes ?? []);
    } catch {
      setDistTree([]);
    }
  };

  const onCreate = async () => {
    const values = await createForm.validateFields();
    const body: CreateUserRequest = {
      openid: values.openid,
      mobile: values.mobile,
      nickname: values.nickname,
      parentId: values.parentId,
    };
    await userApi.create(body);
    message.success('创建成功');
    setCreateOpen(false);
    createForm.resetFields();
    load();
  };

  const onEdit = async () => {
    if (!editTarget) return;
    const values = await editForm.validateFields();
    const body: UpdateUserRequest = {
      mobile: values.mobile,
      nickname: values.nickname,
      parentId: values.parentId,
    };
    await userApi.update(editTarget.id, body);
    message.success('更新成功');
    setEditTarget(null);
    load();
  };

  const onDelete = async (u: User) => {
    await userApi.remove(u.id);
    message.success('已删除');
    load();
  };

  const columns: ColumnsType<User> = [
    { title: 'ID', dataIndex: 'id', width: 80 },
    { title: '昵称', dataIndex: 'nickname', width: 140 },
    { title: '手机号', dataIndex: 'mobile', width: 140 },
    { title: 'OpenID', dataIndex: 'openid', ellipsis: true },
    {
      title: 'Level',
      dataIndex: 'level',
      width: 80,
      render: (v?: number) => <Tag color={v ? 'blue' : 'default'}>{v ?? 0}</Tag>,
    },
    { title: 'Parent', dataIndex: 'parentId', width: 100 },
    {
      title: '操作',
      width: 240,
      fixed: 'right',
      render: (_, u) => (
        <Space>
          <Button size="small" icon={<TeamOutlined />} onClick={() => openDistribution(u)}>
            分销
          </Button>
          <Button
            size="small"
            onClick={() => {
              setEditTarget(u);
              editForm.setFieldsValue({
                mobile: u.mobile,
                nickname: u.nickname,
                parentId: u.parentId,
              });
            }}
          >
            编辑
          </Button>
          <Popconfirm title="确定删除该用户？" onConfirm={() => onDelete(u)}>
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
      title="用户管理"
      extra={
        <Space>
          <Input
            allowClear
            placeholder="昵称/手机号"
            value={keyword}
            onChange={(e) => setKeyword(e.target.value)}
            onPressEnter={() => {
              setPage(1);
              load();
            }}
            style={{ width: 200 }}
            prefix={<SearchOutlined />}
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
      <Table<User>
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

      {/* 新建 */}
      <Modal
        title="新建用户"
        open={createOpen}
        onCancel={() => setCreateOpen(false)}
        onOk={onCreate}
        okText="提交"
        destroyOnClose
      >
        <Form<FormShape> form={createForm} layout="vertical">
          <Form.Item label="OpenID" name="openid">
            <Input placeholder="微信 OpenID" />
          </Form.Item>
          <Form.Item label="手机号" name="mobile">
            <Input placeholder="可选" />
          </Form.Item>
          <Form.Item label="昵称" name="nickname">
            <Input />
          </Form.Item>
          <Form.Item label="Parent ID" name="parentId">
            <Input placeholder="可选；填了会进入三级分销链" />
          </Form.Item>
        </Form>
      </Modal>

      {/* 编辑 */}
      <Modal
        title={editTarget ? `编辑用户 #${editTarget.id}` : '编辑用户'}
        open={Boolean(editTarget)}
        onCancel={() => setEditTarget(null)}
        onOk={onEdit}
        okText="保存"
        destroyOnClose
      >
        <Form<FormShape> form={editForm} layout="vertical">
          <Form.Item label="手机号" name="mobile">
            <Input />
          </Form.Item>
          <Form.Item label="昵称" name="nickname">
            <Input />
          </Form.Item>
          <Form.Item label="Parent ID" name="parentId">
            <Input />
          </Form.Item>
        </Form>
      </Modal>

      {/* 分销树 */}
      <Drawer
        title={distUser ? `用户 #${distUser.id} 的分销网络` : '分销网络'}
        open={distOpen}
        onClose={() => setDistOpen(false)}
        width={520}
      >
        {distTree.length === 0 ? (
          <span style={{ color: '#999' }}>暂无下级</span>
        ) : (
          <Tree
            treeData={distTree.map((n) => ({
              title: `${n.nickname ?? n.userId} (L${n.level ?? 0})`,
              key: n.userId,
            }))}
            defaultExpandAll
          />
        )}
      </Drawer>
    </Card>
  );
}
