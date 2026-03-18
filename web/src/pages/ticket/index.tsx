import { useState, useEffect } from 'react';
import {
  Card, Space, Typography, PageHeader, Table, Tag, Badge, Button, Modal, Form, Input, Select,
  Message, Drawer, Statistic, Grid, Divider, Comment, List
} from '@arco-design/web-react';
import { IconPlus, IconEye, IconDelete, IconDownload } from '@arco-design/web-react/icon';
import request from '../../api/request';
import dayjs from 'dayjs';

const { Row, Col } = Grid;

const priorityMap: Record<string, { color: string; label: string }> = {
  low: { color: 'gray', label: '低' },
  medium: { color: 'arcoblue', label: '中' },
  high: { color: 'orangered', label: '高' },
  urgent: { color: 'red', label: '紧急' },
};

const statusMap: Record<string, { color: string; label: string }> = {
  open: { color: 'arcoblue', label: '待处理' },
  in_progress: { color: 'orangered', label: '处理中' },
  resolved: { color: 'green', label: '已解决' },
  closed: { color: 'gray', label: '已关闭' },
};

export default function TicketPage() {
  const [data, setData] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [summary, setSummary] = useState<any>({});
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [detailDrawer, setDetailDrawer] = useState(false);
  const [detail, setDetail] = useState<any>(null);
  const [comments, setComments] = useState<any[]>([]);
  const [commentText, setCommentText] = useState('');
  const [form] = Form.useForm();

  const fetchData = async () => {
    setLoading(true);
    try {
      const res: any = await request.get('/tickets', { params: { page, pageSize: 10 } });
      setData(res.data.list || []);
      setTotal(res.data.total || 0);
    } finally { setLoading(false); }
  };

  const fetchSummary = async () => {
    try {
      const res: any = await request.get('/tickets/summary');
      setSummary(res.data || {});
    } catch (e) {}
  };

  useEffect(() => { fetchData(); fetchSummary(); }, [page]);

  const handleCreate = async () => {
    const values = await form.validate();
    await request.post('/tickets', values);
    Message.success('工单创建成功');
    setModalVisible(false);
    form.resetFields();
    fetchData();
    fetchSummary();
  };

  const showDetail = async (id: number) => {
    const res: any = await request.get(`/tickets/${id}`);
    setDetail(res.data.ticket);
    setComments(res.data.comments || []);
    setDetailDrawer(true);
  };

  const addComment = async () => {
    if (!commentText.trim() || !detail) return;
    await request.post(`/tickets/${detail.id}/comments`, { content: commentText });
    setCommentText('');
    showDetail(detail.id);
  };

  const handleExport = () => {
    window.open('/api/v1/export/tickets', '_blank');
  };

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '标题', dataIndex: 'title', render: (v: string) => <Typography.Text bold>{v}</Typography.Text> },
    {
      title: '分类', dataIndex: 'category', width: 100,
      render: (c: string) => <Tag bordered>{c || '--'}</Tag>,
    },
    {
      title: '优先级', dataIndex: 'priority', width: 80,
      render: (p: string) => <Tag bordered color={priorityMap[p]?.color}>{priorityMap[p]?.label || p}</Tag>,
    },
    {
      title: '状态', dataIndex: 'status', width: 100,
      render: (s: string) => <Badge status={s === 'closed' ? 'default' : s === 'resolved' ? 'success' : 'processing'}
        text={statusMap[s]?.label || s} />,
    },
    { title: '创建时间', dataIndex: 'createdAt', width: 170, render: (t: string) => dayjs(t).format('YYYY-MM-DD HH:mm') },
    {
      title: '操作', width: 120,
      render: (_: any, record: any) => (
        <Space>
          <Button type="text" size="small" icon={<IconEye />} onClick={() => showDetail(record.id)}>详情</Button>
          <Button type="text" size="small" status="danger" icon={<IconDelete />} onClick={async () => {
            await request.delete(`/tickets/${record.id}`);
            Message.success('已删除');
            fetchData();
          }} />
        </Space>
      ),
    },
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader title="工单系统" subTitle="创建、追踪和管理工单全生命周期"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: 4 }}
        extra={
          <Space>
            <Button icon={<IconDownload />} onClick={handleExport}>导出</Button>
            <Button type="primary" icon={<IconPlus />} onClick={() => setModalVisible(true)}>新建工单</Button>
          </Space>
        }
      />

      {/* Summary cards */}
      <Row gutter={16}>
        {[
          { title: '待处理', value: summary.open || 0, color: 'rgb(var(--arcoblue-6))' },
          { title: '处理中', value: summary.inProgress || 0, color: 'rgb(var(--orangered-6))' },
          { title: '已解决', value: summary.resolved || 0, color: 'rgb(var(--green-6))' },
          { title: '已关闭', value: summary.closed || 0, color: 'var(--color-text-3)' },
        ].map((item, i) => (
          <Col span={6} key={i}>
            <Card bordered={false}><Statistic title={item.title} value={item.value} styleValue={{ color: item.color }} /></Card>
          </Col>
        ))}
      </Row>

      <Card bordered={false}>
        <Table columns={columns} data={data} loading={loading} rowKey="id" border={false}
          pagination={{ current: page, total, onChange: setPage, showTotal: true }} />
      </Card>

      {/* Create modal */}
      <Modal title="新建工单" visible={modalVisible} onCancel={() => setModalVisible(false)} onOk={handleCreate}>
        <Form form={form} layout="vertical">
          <Form.Item label="标题" field="title" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item label="描述" field="content"><Input.TextArea rows={4} /></Form.Item>
          <Row gutter={16}>
            <Col span={12}>
              <Form.Item label="分类" field="category">
                <Select options={[
                  { label: 'Bug', value: 'bug' },
                  { label: '功能需求', value: 'feature' },
                  { label: '技术支持', value: 'support' },
                ]} />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item label="优先级" field="priority" initialValue="medium">
                <Select options={[
                  { label: '低', value: 'low' },
                  { label: '中', value: 'medium' },
                  { label: '高', value: 'high' },
                  { label: '紧急', value: 'urgent' },
                ]} />
              </Form.Item>
            </Col>
          </Row>
        </Form>
      </Modal>

      {/* Detail drawer */}
      <Drawer title="工单详情" visible={detailDrawer} width={640} footer={null}
        onOk={() => setDetailDrawer(false)} onCancel={() => setDetailDrawer(false)}>
        {detail && (
          <Space direction="vertical" size="large" style={{ width: '100%' }}>
            <Typography.Title heading={5}>{detail.title}</Typography.Title>
            <Space>
              <Tag bordered color={priorityMap[detail.priority]?.color}>{priorityMap[detail.priority]?.label}</Tag>
              <Tag bordered color={statusMap[detail.status]?.color}>{statusMap[detail.status]?.label}</Tag>
              <Tag bordered>{detail.category}</Tag>
            </Space>
            <Typography.Paragraph>{detail.content || '无描述'}</Typography.Paragraph>

            <Divider />
            <Typography.Title heading={6}>评论 ({comments.length})</Typography.Title>
            <List dataSource={comments} render={(item: any) => (
              <Comment
                author={item.username}
                content={item.content}
                datetime={dayjs(item.createdAt).format('YYYY-MM-DD HH:mm')}
              />
            )} />
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              <Input.TextArea value={commentText} onChange={setCommentText} placeholder="添加评论..." rows={2} style={{ flex: 1 }} />
              <Button type="primary" onClick={addComment}>提交</Button>
            </div>
          </Space>
        )}
      </Drawer>
    </Space>
  );
}
