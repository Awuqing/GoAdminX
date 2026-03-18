import { useState, useEffect } from 'react';
import {
  Table, Button, Space, Tag, Modal, Form, Input, Select, InputNumber, Message, Popconfirm, Card, Typography, PageHeader, Badge, Divider, Radio
} from '@arco-design/web-react';
import { IconPlus, IconEdit, IconDelete, IconMenu } from '@arco-design/web-react/icon';
import { getMenuTree, createMenu, updateMenu, deleteMenu } from '../../../api/menu';
import PermissionButton from '../../../components/PermissionButton';

const FormItem = Form.Item;

export default function MenuManagement() {
  const [data, setData] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingMenu, setEditingMenu] = useState<any>(null);
  const [flatMenus, setFlatMenus] = useState<any[]>([]);
  const [form] = Form.useForm();

  const fetchData = async () => {
    setLoading(true);
    try {
      const res: any = await getMenuTree();
      setData(res.data || []);
      setFlatMenus(flattenMenus(res.data || []));
    } catch (e) {} finally { setLoading(false); }
  };

  const flattenMenus = (menus: any[], result: any[] = []): any[] => {
    menus.forEach((m: any) => {
      result.push(m);
      if (m.children) flattenMenus(m.children, result);
    });
    return result;
  };

  useEffect(() => { fetchData(); }, []);

  const handleCreate = (parentId = 0) => {
    setEditingMenu(null);
    form.resetFields();
    form.setFieldsValue({ parentId, menuType: 2, visible: 1, status: 1, sort: 0 });
    setModalVisible(true);
  };

  const handleEdit = (record: any) => {
    setEditingMenu(record);
    form.setFieldsValue(record);
    setModalVisible(true);
  };

  const handleDelete = async (id: number) => {
    try {
      await deleteMenu(id);
      Message.success('删除成功');
      fetchData();
    } catch (e) {}
  };

  const handleSubmit = async () => {
    try {
      const values = await form.validate();
      if (editingMenu) {
        await updateMenu(editingMenu.id, values);
        Message.success('更新成功');
      } else {
        await createMenu(values);
        Message.success('创建成功');
      }
      setModalVisible(false);
      fetchData();
    } catch (e) {}
  };

  const menuTypeMap: Record<number, { text: string; color: string }> = {
    1: { text: '目录 (DIR)', color: 'arcoblue' },
    2: { text: '菜单 (VIEW)', color: 'green' },
    3: { text: '按钮 (BTN)', color: 'orange' },
  };

  const columns = [
    { title: '导航节点名称', dataIndex: 'title', width: 220, render: (v: string) => <Typography.Text bold>{v}</Typography.Text> },
    {
      title: '资源类型',
      dataIndex: 'menuType',
      width: 140,
      render: (type: number) => {
        const item = menuTypeMap[type] || { text: '未知', color: 'gray' };
        return <Tag bordered color={item.color} size="small">{item.text}</Tag>;
      },
    },
    { title: '路由装载路径', dataIndex: 'path', width: 200, render: (v: string) => <Typography.Text type="secondary">{v || '-'}</Typography.Text> },
    { title: 'React 组件视图', dataIndex: 'component', width: 200, render: (v: string) => <Typography.Text type="secondary">{v || '-'}</Typography.Text> },
    { title: '接口鉴权指令 (Permission)', dataIndex: 'permission', width: 220, render: (v: string) => <Typography.Text code>{v || '-'}</Typography.Text> },
    { title: '渲染图标', dataIndex: 'icon', width: 120 },
    { title: '优先级排序', dataIndex: 'sort', width: 120 },
    {
      title: '显示状态',
      dataIndex: 'visible',
      width: 120,
      render: (v: number) => (v === 1 ? <Badge status="success" text="显示" /> : <Badge status="warning" text="隐匿" />),
    },
    {
      title: '治理操作',
      width: 200,
      render: (_: any, record: any) => (
        <Space split={<Divider type="vertical" />}>
          {record.menuType !== 3 && (
            <PermissionButton permission="sys:menu:create" type="text" size="small"
              onClick={() => handleCreate(record.id)}>
              派生子节点
            </PermissionButton>
          )}
          <PermissionButton permission="sys:menu:update" type="text" size="small"
            onClick={() => handleEdit(record)}>
            结构重调
          </PermissionButton>
          <Popconfirm title="提示：删除父级菜单会连同子集一并移除，数据无法找回！" onOk={() => handleDelete(record.id)}>
            <PermissionButton permission="sys:menu:delete" type="text" size="small" status="danger">
              剔除
            </PermissionButton>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  const menuTypeValue = Form.useWatch('menuType', form);

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title="系统交互菜单与 UI 元素"
        subTitle="前端路由注册中心及各类组件级可见性鉴权标识"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: '4px' }}
        extra={
          <PermissionButton permission="sys:menu:create" type="primary" icon={<IconPlus />} onClick={() => handleCreate()}>
            装配顶级交互容器
          </PermissionButton>
        }
      />
      
      <Card bordered={false}>
        <Table columns={columns} data={data} loading={loading} rowKey="id" border={false} stripe hover
          childrenColumnName="children" pagination={false} defaultExpandAllRows scroll={{ x: 1600 }} />
      </Card>

      <Modal title={editingMenu ? '重设拓扑结构：' : '装配交互元素'} visible={modalVisible}
        onOk={handleSubmit} onCancel={() => setModalVisible(false)} style={{ width: 680 }}>
        <Form form={form} layout="vertical">
          <FormItem label="上级挂载体" field="parentId" extra="如不选择，则默认在此作为根网关进行挂载">
            <Select placeholder="请指定挂载至某一目录节点" allowClear showSearch>
              <Select.Option value={0}>[顶级路由根节点]</Select.Option>
              {flatMenus.filter((m: any) => m.menuType !== 3).map((m: any) => (
                <Select.Option key={m.id} value={m.id}>
                  {'　'.repeat(getMenuDepth(m, flatMenus))}{m.title}
                </Select.Option>
              ))}
            </Select>
          </FormItem>
          <FormItem label="资源形态与行为特征" field="menuType" rules={[{ required: true }]}>
            <Radio.Group type="button">
              <Radio value={1}>[M] 聚合目录层</Radio>
              <Radio value={2}>[C] 实体功能视图</Radio>
              <Radio value={3}>[A] 单体原子操作(Btn)</Radio>
            </Radio.Group>
          </FormItem>
          <FormItem label="UI 面板显示名称" field="title" rules={[{ required: true, message: '菜单中展示的中文字体' }]}>
            <Input placeholder="如：超级用户管理" />
          </FormItem>
          {menuTypeValue !== 3 && (
            <>
              <FormItem label="路由特征字 (Route Name)" field="name"><Input placeholder="保持与组件 defineOptions Name 一致" /></FormItem>
              <FormItem label="URL 拦截地址 (Path)" field="path"><Input placeholder="如: /system/user" /></FormItem>
              {menuTypeValue === 2 && (
                <FormItem label="React Component 指向" field="component"><Input placeholder="如: system/user/index (/pages 目录下的相对路径)" /></FormItem>
              )}
              <FormItem label="Arco Icon 标识" field="icon"><Input placeholder="如: IconUser (要求包含 Icon 前缀)" /></FormItem>
            </>
          )}
          {menuTypeValue === 3 && (
            <FormItem label="全局权限指令 (Permisson Key)" field="permission" rules={[{ required: true }]}><Input placeholder="与 Casbin 中间件规则严格映射，如: sys:user:create" /></FormItem>
          )}
          <FormItem label="左侧侧边栏可见度" field="visible">
            <Radio.Group type="button">
              <Radio value={1}>渲染至菜单</Radio>
              <Radio value={2}>保持隐匿态</Radio>
            </Radio.Group>
          </FormItem>
          <FormItem label="路由拦截态" field="status">
            <Radio.Group type="button">
              <Radio value={1}>🟢 激活并可达</Radio>
              <Radio value={2}>🔴 阻断网络请求</Radio>
            </Radio.Group>
          </FormItem>
          <FormItem label="拓扑权值" field="sort"><InputNumber placeholder="0~999，用于左侧菜单排序渲染" min={0} /></FormItem>
        </Form>
      </Modal>
    </Space>
  );
}

function getMenuDepth(menu: any, allMenus: any[]): number {
  let depth = 0;
  let current = menu;
  while (current.parentId && current.parentId !== 0) {
    depth++;
    current = allMenus.find((m: any) => m.id === current.parentId) || { parentId: 0 };
  }
  return depth;
}
