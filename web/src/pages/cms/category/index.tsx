import { useState, useEffect } from 'react';
import { Card, Table, Button, Modal, Form, Input, InputNumber, Select, Space, Tag, Message, PageHeader } from '@arco-design/web-react';
import { IconPlus, IconEdit, IconDelete } from '@arco-design/web-react/icon';
import request from '../../../api/request';

const FormItem = Form.Item;

export default function CmsCategoryPage() {
  const [data, setData] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [visible, setVisible] = useState(false);
  const [editItem, setEditItem] = useState<any>(null);
  const [form] = Form.useForm();

  const fetchData = async () => {
    setLoading(true);
    try {
      const res: any = await request.get('/cms/categories');
      setData(res.data || []);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchData(); }, []);

  const handleSubmit = async () => {
    try {
      const values = await form.validate();
      if (editItem) {
        await request.put(`/cms/categories/${editItem.id}`, values);
        Message.success('更新成功');
      } else {
        await request.post('/cms/categories', values);
        Message.success('创建成功');
      }
      setVisible(false);
      fetchData();
    } catch {}
  };

  const handleDelete = (id: number) => {
    Modal.confirm({
      title: '确认删除', content: '删除分类后不可恢复',
      onOk: async () => { await request.delete(`/cms/categories/${id}`); Message.success('删除成功'); fetchData(); },
    });
  };

  const openEdit = (item?: any) => {
    setEditItem(item || null);
    form.resetFields();
    if (item) { form.setFieldsValue(item); } else { form.setFieldsValue({ status: 1, sort: 0, parentId: 0 }); }
    setVisible(true);
  };

  const columns = [
    { title: '分类名称', dataIndex: 'name' },
    { title: 'Slug', dataIndex: 'slug' },
    { title: '排序', dataIndex: 'sort', width: 80 },
    { title: '状态', dataIndex: 'status', render: (v: number) => <Tag bordered color={v === 1 ? 'green' : 'red'}>{v === 1 ? '启用' : '禁用'}</Tag> },
    {
      title: '操作', width: 160, render: (_: unknown, record: any) => (
        <Space>
          <Button type="text" icon={<IconEdit />} size="small" onClick={() => openEdit(record)}>编辑</Button>
          <Button type="text" status="danger" icon={<IconDelete />} size="small" onClick={() => handleDelete(record.id)}>删除</Button>
        </Space>
      ),
    },
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title="内容分类网络"
        subTitle="树状层级维护 CMS 资讯板块的聚合索引"
        extra={<Button type="primary" icon={<IconPlus />} onClick={() => openEdit()}>新增分类网络节点</Button>}
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: '4px' }}
      />
      <Card bordered={false}>
        <Table rowKey="id" columns={columns} data={data} loading={loading} border={false} pagination={false} stripe hover defaultExpandAllRows />

      <Modal title={editItem ? '编辑分类' : '新增分类'} visible={visible} onCancel={() => setVisible(false)} onOk={handleSubmit} autoFocus={false} unmountOnExit>
        <Form form={form} layout="vertical">
          <FormItem label="父级ID" field="parentId"><InputNumber min={0} /></FormItem>
          <FormItem label="分类名称" field="name" rules={[{ required: true }]}><Input /></FormItem>
          <FormItem label="Slug" field="slug"><Input placeholder="URL别名" /></FormItem>
          <FormItem label="排序" field="sort"><InputNumber min={0} /></FormItem>
          <FormItem label="状态" field="status" rules={[{ required: true }]}>
            <Select options={[{ label: '启用', value: 1 }, { label: '禁用', value: 2 }]} />
          </FormItem>
          <FormItem label="备注" field="remark"><Input.TextArea /></FormItem>
        </Form>
      </Modal>
      </Card>
    </Space>
  );
}
