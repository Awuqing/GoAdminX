import { useState, useEffect } from 'react';
import {
  Table, Button, Input, Space, Tag, Modal, Form, Select, Message, Popconfirm, Tree, Card, Typography, Tabs, PageHeader, Badge, Divider, Radio
} from '@arco-design/web-react';
import { IconPlus, IconSearch, IconRefresh, IconEdit, IconDelete } from '@arco-design/web-react/icon';
import { getRoleList, createRole, updateRole, deleteRole } from '../../../api/role';
import { getMenuTree } from '../../../api/menu';
import request from '../../../api/request';
import PermissionButton from '../../../components/PermissionButton';

const FormItem = Form.Item;
const TabPane = Tabs.TabPane;

export default function RoleManagement() {
  const [data, setData] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [loading, setLoading] = useState(false);
  const [keyword, setKeyword] = useState('');
  
  const [modalVisible, setModalVisible] = useState(false);
  const [editingRole, setEditingRole] = useState<any>(null);
  
  // 菜单树数据
  const [menuTree, setMenuTree] = useState<any[]>([]);
  const [checkedMenuKeys, setCheckedMenuKeys] = useState<any[]>([]);
  
  // API树数据 (Casbin)
  const [apiGroups, setApiGroups] = useState<any[]>([]);
  const [checkedApiKeys, setCheckedApiKeys] = useState<any[]>([]);
  
  const [form] = Form.useForm();

  const fetchData = async () => {
    setLoading(true);
    try {
      const res: any = await getRoleList({ page, pageSize, keyword });
      setData(res.data.list || []);
      setTotal(res.data.total || 0);
    } catch (e) {} finally { setLoading(false); }
  };

  const fetchMenuTree = async () => {
    try {
      const res: any = await getMenuTree();
      setMenuTree(res.data || []);
    } catch (e) {}
  };

  const fetchApiGroups = async () => {
    try {
      const res: any = await request.get('/apis/all');
      setApiGroups(res.data || []);
    } catch (e) {}
  };

  useEffect(() => { fetchData(); }, [page, pageSize]);
  useEffect(() => { fetchMenuTree(); fetchApiGroups(); }, []);

  const convertMenuToTree = (menus: any[]): any[] => menus.map((m: any) => ({
    key: `menu-${m.id}`, title: m.title, children: m.children ? convertMenuToTree(m.children) : []
  }));

  const convertApiToTree = (groups: any[]): any[] => groups.map((g: any) => ({
    key: `group-${g.group}`, 
    title: g.group, 
    children: g.apis.map((a: any) => ({ 
      key: `api-${a.id}`, 
      title: `${a.description} (${a.method} ${a.path})` 
    }))
  }));

  const handleCreate = () => {
    setEditingRole(null);
    form.resetFields();
    form.setFieldsValue({ status: 1 });
    setCheckedMenuKeys([]);
    setCheckedApiKeys([]);
    setModalVisible(true);
  };

  const handleEdit = async (record: any) => {
    setEditingRole(record);
    form.setFieldsValue(record);
    setCheckedMenuKeys(record.menus?.map((m: any) => `menu-${m.id}`) || []);
    
    // 获取角色的 Casbin API 权限
    if (record.roleKey !== 'admin') {
      try {
        const res: any = await request.get('/casbin/role-apis', { params: { roleKey: record.roleKey } });
        setCheckedApiKeys((res.data || []).map((id: number) => `api-${id}`));
      } catch (e) {
        setCheckedApiKeys([]);
      }
    }
    
    setModalVisible(true);
  };

  const handleDelete = async (id: number) => {
    try {
      await deleteRole(id);
      Message.success('删除成功');
      fetchData();
    } catch (e) {}
  };

  const handleSubmit = async () => {
    try {
      const values = await form.validate();
      
      // 提取纯数字ID
      const menuIds = checkedMenuKeys.filter(k => String(k).startsWith('menu-')).map(k => parseInt(String(k).replace('menu-', '')));
      
      let savedRoleKey = values.roleKey;
      
      if (editingRole) {
        await updateRole(editingRole.id, { ...values, menuIds });
        Message.success('基本信息与菜单更新成功');
        savedRoleKey = editingRole.roleKey;
      } else {
        await createRole({ ...values, menuIds });
        Message.success('角色创建成功');
      }

      // 同步 API 权限 (Casbin) - 如果不是超级管理员
      if (savedRoleKey !== 'admin') {
        const apiIds = checkedApiKeys.filter(k => String(k).startsWith('api-')).map(k => parseInt(String(k).replace('api-', '')));
        // 构造选中的 APIs 数组
        const selectedApis: {path: string, method: string}[] = [];
        apiGroups.forEach(g => {
          g.apis.forEach((a: any) => {
            if (apiIds.includes(a.id)) {
              selectedApis.push({ path: a.path, method: a.method });
            }
          });
        });
        
        await request.put('/casbin/policies', {
          roleKey: savedRoleKey,
          apis: selectedApis
        });
        Message.success('API 权限同步成功');
      }

      setModalVisible(false);
      fetchData();
    } catch (e) {}
  };

  const columns = [
    { title: '角色业务标识', dataIndex: 'roleName', width: 160, render: (v: string) => <Typography.Text bold>{v}</Typography.Text> },
    { title: '控制平面键 (Role Key)', dataIndex: 'roleKey', width: 180, render: (v: string) => <Tag bordered color="arcoblue">{v}</Tag> },
    {
      title: '当前生命周期',
      dataIndex: 'status',
      width: 140,
      render: (status: number) => (
        status === 1 ? <Badge status="success" text="高可用" /> : <Badge status="error" text="访问熔断" />
      ),
    },
    { title: '业务域描述', dataIndex: 'remark', width: 240, render: (v: string) => <Typography.Text type="secondary">{v || '-'}</Typography.Text> },
    {
      title: '治理操作',
      width: 160,
      render: (_: any, record: any) => (
        <Space split={<Divider type="vertical" />}>
          <PermissionButton permission="sys:role:update" type="text" size="small" onClick={() => handleEdit(record)}>
            综合配置
          </PermissionButton>
          {record.roleKey !== 'admin' && (
            <Popconfirm title="确定销毁该角色关联的所有权限体系吗？此操作涉及Casbin核心引擎数据清理。" onOk={() => handleDelete(record.id)}>
              <PermissionButton permission="sys:role:delete" type="text" size="small" status="danger">
                回收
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
        title="系统角色与访问控制"
        subTitle="资源访问隔离与业务职能边界判定矩阵"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px' }}
        extra={
          <PermissionButton permission="sys:role:create" type="primary" icon={<IconPlus />} onClick={handleCreate}>
            颁布新角色体系
          </PermissionButton>
        }
      />
      
      <Card bordered={false}>
        <Space direction="vertical" size="large" style={{ width: '100%' }}>
          <Space>
            <Input prefix={<IconSearch />} placeholder="全局搜索角色名称 / 业务标识" value={keyword} onChange={setKeyword} onPressEnter={fetchData} style={{ width: 320 }} allowClear />
            <Button icon={<IconSearch />} type="primary" onClick={fetchData}>深度查询</Button>
            <Button icon={<IconRefresh />} onClick={() => { setKeyword(''); setPage(1); fetchData(); }}>清空索引返回</Button>
          </Space>

          <Table columns={columns} data={data} loading={loading} rowKey="id" border={false} stripe hover
            pagination={{ current: page, pageSize, total, showTotal: true, sizeCanChange: true, onChange: (p, ps) => { setPage(p); setPageSize(ps); }}} />
        </Space>
      </Card>

      <Modal title={editingRole ? `角色沙盒资源治理: ${editingRole.roleName}` : '颁布新角色控制平面'} visible={modalVisible} onOk={handleSubmit} onCancel={() => setModalVisible(false)} style={{ width: 720 }}>
        <Form form={form} layout="vertical">
          <Tabs defaultActiveTab="1" type="rounded">
            <TabPane key="1" title="基准身份注册">
              <FormItem label="唯一路由识别网段 (Role Key)" field="roleKey" rules={[{ required: true, message: '全局唯一的英文字符串标识' }]} disabled={!!editingRole} extra="注：一经写入中枢不可篡改，物理绑定 Casbin 底层算子。">
                <Input placeholder="建议标准英文业务实体，如: system_auditor" />
              </FormItem>
              <FormItem label="运营观测全称 (Role Name)" field="roleName" rules={[{ required: true, message: '面向人类的可读中文标识' }]}>
                <Input placeholder="如: 高级安全审计员" />
              </FormItem>
              <FormItem label="渲染栈优先权重 (Sort)" field="sort"><Input type="number" placeholder="影响部分平面的默认展示顺位" /></FormItem>
              <FormItem label="全局调度联机态" field="status">
                <Radio.Group type="button" disabled={editingRole?.roleKey === 'admin'}>
                  <Radio value={1}>🟢 使能</Radio>
                  <Radio value={2}>🔴 阻断</Radio>
                </Radio.Group>
              </FormItem>
              <FormItem label="上下文附注" field="remark"><Input.TextArea placeholder="简明扼要描述该角色的设立初衷、承载的业务域流转职责..." /></FormItem>
            </TabPane>
            
            <TabPane key="2" title="前端视图树裁剪" disabled={editingRole?.roleKey === 'admin'}>
              <div style={{ height: 360, overflow: 'auto', border: '1px solid var(--color-border)', borderRadius: 4, padding: 12, background: 'var(--color-bg-1)' }}>
                {editingRole?.roleKey === 'admin' ? (
                  <Typography.Text type="secondary">最高规格内置身份：[admin] 特权账号强制全节点路由放行，无法也无需裁切视图面。</Typography.Text>
                ) : (
                  <Tree checkable treeData={convertMenuToTree(menuTree)} checkedKeys={checkedMenuKeys} onCheck={(keys: any) => setCheckedMenuKeys(keys)} />
                )}
              </div>
            </TabPane>
            
            <TabPane key="3" title="后端接口调用墙 (Casbin Sandbox)" disabled={editingRole?.roleKey === 'admin'}>
              <div style={{ height: 360, overflow: 'auto', border: '1px solid var(--color-border)', borderRadius: 4, padding: 12, background: 'var(--color-bg-1)' }}>
                {editingRole?.roleKey === 'admin' ? (
                  <Typography.Text type="secondary">最高规格内置身份：[admin] 特权访问直接击穿 Casbin 拦截器保护，默认全资源可达。</Typography.Text>
                ) : (
                  <Tree checkable treeData={convertApiToTree(apiGroups)} checkedKeys={checkedApiKeys} onCheck={(keys: any) => setCheckedApiKeys(keys)} />
                )}
              </div>
            </TabPane>
          </Tabs>
        </Form>
      </Modal>
    </Space>
  );
}

