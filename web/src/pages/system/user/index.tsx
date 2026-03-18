import { useState, useEffect } from 'react';
import {
  Table, Button, Input, Space, Tag, Modal, Form, Select, Message, Switch, Popconfirm, Card, Typography, PageHeader, Badge, Divider, Grid, Avatar, Upload
} from '@arco-design/web-react';
import { IconPlus, IconSearch, IconRefresh, IconEdit, IconDelete, IconUpload, IconDownload } from '@arco-design/web-react/icon';
import { getUserList, createUser, updateUser, deleteUser, updateUserStatus, resetUserPassword } from '../../../api/user';
import { getAllRoles } from '../../../api/role';
import PermissionButton from '../../../components/PermissionButton';

const FormItem = Form.Item;
const Row = Grid.Row;
const Col = Grid.Col;

const avatarColorList = ['#f56a00', '#7265e6', '#ffbf00', '#00a2ae', '#14a9f8', '#00d0b8'];
const getAvatarColor = (name: string) => {
  let sum = 0;
  for (let i = 0; i < (name || '').length; i++) sum += name.charCodeAt(i);
  return avatarColorList[sum % avatarColorList.length];
};

const tagColorList = ['arcoblue', 'green', 'orange', 'purple', 'cyan', 'magenta'];
const getTagColor = (index: number) => tagColorList[index % tagColorList.length];

export default function UserManagement() {
  const [data, setData] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [loading, setLoading] = useState(false);
  const [keyword, setKeyword] = useState('');
  const [modalVisible, setModalVisible] = useState(false);
  const [editingUser, setEditingUser] = useState<any>(null);
  const [allRoles, setAllRoles] = useState<any[]>([]);
  const [form] = Form.useForm();

  const fetchData = async () => {
    setLoading(true);
    try {
      const res: any = await getUserList({ page, pageSize, keyword });
      setData(res.data.list || []);
      setTotal(res.data.total || 0);
    } catch (e) {} finally { setLoading(false); }
  };

  const fetchRoles = async () => {
    try {
      const res: any = await getAllRoles();
      setAllRoles(res.data || []);
    } catch (e) {}
  };

  useEffect(() => { fetchData(); }, [page, pageSize]);
  useEffect(() => { fetchRoles(); }, []);

  const handleCreate = () => {
    setEditingUser(null);
    form.resetFields();
    form.setFieldsValue({ status: 1 });
    setModalVisible(true);
  };

  const handleEdit = (record: any) => {
    setEditingUser(record);
    form.setFieldsValue({
      ...record,
      roleIds: record.roles?.map((r: any) => r.id) || [],
    });
    setModalVisible(true);
  };

  const handleDelete = async (id: number) => {
    try {
      await deleteUser(id);
      Message.success('操作成功：干员已永久除名');
      fetchData();
    } catch (e) {}
  };

  const handleSubmit = async () => {
    try {
      const values = await form.validate();
      if (editingUser) {
        await updateUser(editingUser.id, values);
        Message.success('配置矩阵已被云端接受');
      } else {
        await createUser(values);
        Message.success('终端入局：员工授权成功');
      }
      setModalVisible(false);
      fetchData();
    } catch (e) {}
  };

  const handleStatusChange = async (id: number, status: boolean) => {
    try {
      await updateUserStatus(id, status ? 1 : 2);
      Message.success('终端联机状态切换已下发');
      fetchData();
    } catch (e) {}
  };

  const handleResetPassword = async (id: number) => {
    try {
      await resetUserPassword(id);
      Message.success('物理重置：密钥已恢复至出厂 123456');
    } catch (e) {}
  };

  const columns = [
    { 
      title: '主账号基址名', 
      dataIndex: 'username', 
      width: 200, 
      render: (v: string) => (
        <Space>
          <Avatar size={32} style={{ backgroundColor: getAvatarColor(v) }}>
            {v ? v.charAt(0).toUpperCase() : '?'}
          </Avatar>
          <Typography.Text bold>{v}</Typography.Text>
        </Space>
      ) 
    },
    { title: '自然人通称', dataIndex: 'nickname', width: 140 },
    { title: '加密通讯频段 (Email)', dataIndex: 'email', width: 220, render: (v: string) => <Typography.Text type="secondary">{v || '保密信道'}</Typography.Text> },
    { title: '移动矩阵终端码', dataIndex: 'phone', width: 150 },
    {
      title: '服役组织架构',
      dataIndex: 'department',
      width: 140,
      render: (dept: any) => dept?.deptName || '-',
    },
    {
      title: '安全资源调度等级 (Roles)',
      dataIndex: 'roles',
      width: 260,
      render: (roles: any[]) => roles?.map((r: any, idx: number) => (
        <Tag key={r.id} color={getTagColor(idx)} style={{ marginRight: 6, marginBottom: 4 }}>{r.roleName}</Tag>
      )) || <Typography.Text type="secondary">访客态</Typography.Text>,
    },
    {
      title: '运行时联机态',
      dataIndex: 'status',
      width: 140,
      render: (status: number, record: any) => (
        <div onClick={(e: any) => e.stopPropagation()} style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
          <Switch
            size="small"
            checked={status === 1}
            onChange={(val) => handleStatusChange(record.id, val)}
            disabled={record.username === 'admin'}
          />
          {status === 1 ? <Badge status="success" text="活跃链路" /> : <Badge status="error" text="访问阻断" />}
        </div>
      ),
    },
    {
      title: '控制台动作集',
      width: 200,
      render: (_: any, record: any) => (
        <Space split={<Divider type="vertical" />}>
          <PermissionButton permission="sys:user:update" type="text" size="small" onClick={() => handleEdit(record)}>
            提权配置
          </PermissionButton>
          <Button type="text" size="small" onClick={() => handleResetPassword(record.id)}>
            密钥重置
          </Button>
          {record.username !== 'admin' && (
            <Popconfirm title="强制断网：确定将此虚拟身份销毁吗？其持有的关联资产将全部回收重构。" onOk={() => handleDelete(record.id)}>
              <PermissionButton permission="sys:user:delete" type="text" size="small" status="danger">
                注销节点
              </PermissionButton>
            </Popconfirm>
          )}
        </Space>
      ),
    },
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title="系统用户管理"
        subTitle="企业架构体系的骨干网络，中心化的人员账号与授权总控。分配高危沙盒权限时请遵循【最小寻址放行原理】。"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: '4px' }}
        extra={
          <Space>
            <Upload
              action="/api/v1/import/users"
              accept=".csv"
              showUploadList={false}
              headers={{ Authorization: `Bearer ${localStorage.getItem('token') || ''}` }}
              onChange={(fileList, file) => {
                if (file.status === 'done') {
                  Message.success((file.response as any)?.message || '导入成功');
                  fetchData();
                } else if (file.status === 'error') {
                  Message.error('导入失败');
                }
              }}
            >
              <Button icon={<IconUpload />}>导入 CSV</Button>
            </Upload>
            <Button icon={<IconDownload />} onClick={() => window.open('/api/v1/export/users', '_blank')}>
              导出 CSV
            </Button>
            <PermissionButton permission="sys:user:create" type="primary" icon={<IconPlus />} onClick={handleCreate}>
              创建新员工
            </PermissionButton>
          </Space>
        }
      />
      
      <Card bordered={false}>
        <Space direction="vertical" size="large" style={{ width: '100%' }}>
          <Space>
            <Input
              prefix={<IconSearch />}
              placeholder="跨全域扫描：账户特征字 / 昵称 / SSL邮箱..."
              value={keyword}
              onChange={setKeyword}
              onPressEnter={fetchData}
              style={{ width: 340 }}
              allowClear
            />
            <Button icon={<IconSearch />} type="primary" onClick={fetchData}>精准拦截检出</Button>
            <Button icon={<IconRefresh />} onClick={() => { setKeyword(''); setPage(1); fetchData(); }}>清空索引返回池内</Button>
          </Space>

          <Table
            columns={columns}
            data={data}
            loading={loading}
            rowKey="id"
            pagination={{
              current: page,
              pageSize,
              total,
              showTotal: true,
              sizeCanChange: true,
              onChange: (p, ps) => { setPage(p); setPageSize(ps); },
            }}
            scroll={{ x: 1400 }}
            border={false}
            stripe
            hover
          />
        </Space>
      </Card>

      <Modal
        title={editingUser ? `终端节点配置矩阵: ${editingUser.username}` : '开通新系统账号链路'}
        visible={modalVisible}
        onOk={handleSubmit}
        onCancel={() => setModalVisible(false)}
        autoFocus={false}
        focusLock
        style={{ width: 720 }}
      >
        <Form form={form} layout="vertical">
          <Row gutter={24}>
            {/* 左半区 */}
            <Col span={12}>
              {!editingUser && (
                <>
                  <FormItem label="登录账号基名 (Username)" field="username" rules={[{ required: true, message: '请输入系统唯一识别符' }]}>
                    <Input placeholder="建议标准花名 (如: zhangsan)" />
                  </FormItem>
                  <FormItem label="根节点初始密码 (Password)" field="password" rules={[{ required: true, message: '必须赋予首发通行密钥' }]}>
                    <Input.Password placeholder="员工越权接入后需建议更改" />
                  </FormItem>
                </>
              )}
              <FormItem label="自然人代号 (Nickname)" field="nickname">
                <Input placeholder="输入中文汉字真名便于管理观测" />
              </FormItem>
              <FormItem label="硬件终端设备号 (Phone)" field="phone">
                <Input placeholder="绑定随身移动蜂窝设备" />
              </FormItem>
            </Col>

            {/* 右半区 */}
            <Col span={12}>
              <FormItem label="企业电子收发站 (Email)" field="email" rules={[{ type: 'email', message: '信道语法不合法' }]}>
                <Input placeholder="如业务邮箱: ex@company.com" />
              </FormItem>
              <FormItem label="搭载权限基站 (RBAC Roles Roles)" field="roleIds">
                <Select mode="multiple" placeholder="挂接Casbin底层拦截策略池" allowClear>
                  {allRoles.map((role: any) => (
                    <Select.Option key={role.id} value={role.id}>
                      <Badge color="arcoblue" text={role.roleName} />
                    </Select.Option>
                  ))}
                </Select>
              </FormItem>
              <FormItem label="全局调度联机态" field="status">
                <Select disabled={editingUser?.username === 'admin'}>
                  <Select.Option value={1}>🟢 保持连接链路高可用</Select.Option>
                  <Select.Option value={2}>🔴 强制拦截丢弃一切握手</Select.Option>
                </Select>
              </FormItem>
            </Col>
          </Row>
        </Form>
      </Modal>
    </Space>
  );
}
