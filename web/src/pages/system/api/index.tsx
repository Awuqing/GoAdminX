import { useState, useEffect } from 'react';
import {
  Table, Button, Input, Space, Card, Typography, Modal, Form, Select, Message, Popconfirm, Tag, PageHeader
} from '@arco-design/web-react';
import { IconPlus, IconRefresh, IconSearch, IconEdit, IconDelete } from '@arco-design/web-react/icon';
import request from '../../../api/request';
import PermissionButton from '../../../components/PermissionButton';

const FormItem = Form.Item;

export default function APIResourceManagement() {
  const [data, setData] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [loading, setLoading] = useState(false);
  const [keyword, setKeyword] = useState('');
  const [group, setGroup] = useState<string | undefined>();
  const [groups, setGroups] = useState<string[]>([]);
  
  const [modalVisible, setModalVisible] = useState(false);
  const [editingApi, setEditingApi] = useState<any>(null);
  const [form] = Form.useForm();

  const fetchData = async () => {
    setLoading(true);
    try {
      const res: any = await request.get('/apis', { params: { page, pageSize, keyword, group } });
      setData(res.data.list || []);
      setTotal(res.data.total || 0);
    } catch (e) {} finally {
      setLoading(false);
    }
  };

  const fetchGroups = async () => {
    try {
      const res: any = await request.get('/apis/groups');
      setGroups(res.data || []);
    } catch (e) {}
  };

  useEffect(() => { fetchData(); }, [page, pageSize, group]);
  useEffect(() => { fetchGroups(); }, []);

  const handleCreate = () => {
    setEditingApi(null);
    form.resetFields();
    setModalVisible(true);
  };

  const handleEdit = (record: any) => {
    setEditingApi(record);
    form.setFieldsValue(record);
    setModalVisible(true);
  };

  const handleDelete = async (id: number) => {
    try {
      await request.delete(`/apis/${id}`);
      Message.success('删除成功');
      fetchData();
      fetchGroups();
    } catch (e) {}
  };

  const handleSubmit = async () => {
    try {
      const values = await form.validate();
      if (editingApi) {
        await request.put(`/apis/${editingApi.id}`, values);
        Message.success('更新成功');
      } else {
        await request.post('/apis', values);
        Message.success('创建成功');
      }
      setModalVisible(false);
      fetchData();
      fetchGroups();
    } catch (e) {}
  };

  const getMethodColor = (method: string) => {
    const map: any = { GET: 'green', POST: 'blue', PUT: 'arcoblue', DELETE: 'red' };
    return map[method?.toUpperCase()] || 'gray';
  };

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 80 },
    { title: '所属分组', dataIndex: 'group', width: 140 },
    { title: 'API描述', dataIndex: 'description', width: 200 },
    {
      title: '请求方法',
      dataIndex: 'method',
      width: 120,
      render: (method: string) => <Tag bordered color={getMethodColor(method)}>{method}</Tag>,
    },
    { title: 'API路径', dataIndex: 'path', width: 300, render: (path: string) => <Typography.Text copyable>{path}</Typography.Text> },
    {
      title: '操作',
      width: 200,
      render: (_: any, record: any) => (
        <Space>
          <PermissionButton permission="sys:api:update" type="text" size="small" icon={<IconEdit />} onClick={() => handleEdit(record)}>
            编辑
          </PermissionButton>
          <Popconfirm title="提示：删除 API 将同步清理相关 Casbin 策略，确定删除吗？" onOk={() => handleDelete(record.id)}>
            <PermissionButton permission="sys:api:delete" type="text" size="small" status="danger" icon={<IconDelete />}>
              删除
            </PermissionButton>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title="系统 API 接口资源集"
        subTitle="底层原子能力的边界注册与 Casbin 安全网关配置策略池"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: '4px' }}
        extra={
          <PermissionButton permission="sys:api:create" type="primary" icon={<IconPlus />} onClick={handleCreate}>
            注册新资源口
          </PermissionButton>
        }
      />

      <Card bordered={false}>
        <Space direction="vertical" size="medium" style={{ width: '100%' }}>
          <Space>
            <Select
              placeholder="按业务子域聚合筛选"
              value={group}
              onChange={(g) => { setGroup(g); setPage(1); }}
              allowClear
              style={{ width: 220 }}
            >
              {groups.map((g) => <Select.Option key={g} value={g}>{g}</Select.Option>)}
            </Select>
            <Input 
              prefix={<IconSearch />} 
              placeholder="索引接口 Path 装载图谱或注释..." 
              value={keyword}
              onChange={setKeyword}
              onPressEnter={fetchData}
              style={{ width: 340 }} 
              allowClear 
            />
            <Button icon={<IconSearch />} type="primary" onClick={fetchData}>精准拦截</Button>
            <Button icon={<IconRefresh />} onClick={() => { setKeyword(''); setGroup(undefined); setPage(1); fetchData(); }}>清空索引返回库</Button>
          </Space>

          <Table 
            columns={columns} 
            data={data} 
            loading={loading} 
            rowKey="id" 
            border={false} 
            stripe
            hover
            pagination={{
              current: page,
              pageSize,
              total,
              showTotal: true,
              sizeCanChange: true,
              onChange: (p, ps) => { setPage(p); setPageSize(ps); }
            }} 
          />
        </Space>
      </Card>

      <Modal
        title={editingApi ? '重写API资源规范' : '注册全新API通道'}
        visible={modalVisible}
        onOk={handleSubmit}
        onCancel={() => setModalVisible(false)}
        style={{ width: 520 }}
      >
        <Form form={form} layout="vertical">
          <FormItem label="业务编排分组层 (Group)" field="group" rules={[{ required: true, message: '请输入或选择分组' }]}>
            <Select placeholder="如：系统鉴权类、审计日志类" showSearch allowCreate>
              {groups.map((g) => <Select.Option key={g} value={g}>{g}</Select.Option>)}
            </Select>
          </FormItem>
          <FormItem label="接口通信备注 (Description)" field="description" rules={[{ required: true, message: '请输入描述' }]}>
            <Input placeholder="如：获取全量审计操作列表" />
          </FormItem>
          <FormItem label="传输层握手协议 (HTTP Method)" field="method" rules={[{ required: true, message: '请选择请求方法' }]}>
            <Select placeholder="限定符合 RESTFul 架构的动词">
              {['GET', 'POST', 'PUT', 'DELETE'].map(m => <Select.Option key={m} value={m}>{m}</Select.Option>)}
            </Select>
          </FormItem>
          <FormItem label="服务路由挂载端点 (API Path)" field="path" rules={[{ required: true, message: '请输入API路径' }]}>
            <Input placeholder="如：/api/v1/system/monitor" />
          </FormItem>
        </Form>
      </Modal>
    </Space>
  );
}
