import { useState, useEffect } from 'react';
import { Card, Table, Button, Modal, Form, Input, Space, Tag, Message, Typography, PageHeader, Divider } from '@arco-design/web-react';
import { IconPlus, IconEdit, IconDelete } from '@arco-design/web-react/icon';
import request from '../../../api/request';

const FormItem = Form.Item;

export default function CmsTagPage() {
  const [data, setData] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [visible, setVisible] = useState(false);
  const [editItem, setEditItem] = useState<any>(null);
  const [form] = Form.useForm();

  const fetchData = async () => {
    setLoading(true);
    try {
      const res: any = await request.get('/cms/tags');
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
        await request.put(`/cms/tags/${editItem.id}`, values);
        Message.success('更新成功');
      } else {
        await request.post('/cms/tags', values);
        Message.success('创建成功');
      }
      setVisible(false);
      fetchData();
    } catch {}
  };

  const handleDelete = (id: number) => {
    Modal.confirm({
      title: '确认删除', content: '删除标签将同步清除文章关联',
      onOk: async () => { await request.delete(`/cms/tags/${id}`); Message.success('删除成功'); fetchData(); },
    });
  };

  const openEdit = (item?: any) => {
    setEditItem(item || null);
    form.resetFields();
    if (item) { form.setFieldsValue(item); }
    setVisible(true);
  };

  const columns = [
    { title: '标签名', dataIndex: 'name', render: (v: string) => <Typography.Text bold>{v}</Typography.Text> },
    { title: '特征字符(Slug)', dataIndex: 'slug', render: (v: string) => <Typography.Text type="secondary">{v}</Typography.Text> },
    { title: '主题色', dataIndex: 'color', render: (v: string) => v ? <Tag color={v} bordered>{v}</Tag> : <Tag color="gray">默认配置</Tag> },
    {
      title: '操作', width: 160, render: (_: unknown, record: any) => (
        <Space split={<Divider type="vertical" />}>
          <Button type="text" size="small" onClick={() => openEdit(record)}>编辑标签</Button>
          <Button type="text" status="danger" size="small" onClick={() => handleDelete(record.id)}>删除</Button>
        </Space>
      ),
    },
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title="内容标签管理"
        subTitle="统一维护和管理所有新闻资讯或文章的相关标签"
        extra={<Button type="primary" icon={<IconPlus />} onClick={() => openEdit()}>创建新标签</Button>}
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: '4px' }}
      />
      
      <Card bordered={false}>
        <Table rowKey="id" columns={columns} data={data} loading={loading} pagination={false} stripe hover border={false} />

        <Modal title={editItem ? '编辑核心标签' : '创建新标签'} visible={visible} onCancel={() => setVisible(false)} onOk={handleSubmit} autoFocus={false} unmountOnExit style={{ width: 500 }}>
          <Form form={form} layout="vertical">
            <FormItem label="标签名" field="name" rules={[{ required: true }]}><Input placeholder="短小精悍的标签名，如: 人工智能" /></FormItem>
            <FormItem label="URL 特征字符 (Slug)" field="slug"><Input placeholder="小写字母或数字组合: ai-tech" /></FormItem>
            <FormItem label="展示主题色" field="color"><Input placeholder="支持 Arco 标准色名 (如 arcoblue, red) 或 HEX" /></FormItem>
          </Form>
        </Modal>
      </Card>
    </Space>
  );
}
