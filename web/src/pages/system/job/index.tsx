import { useState, useEffect } from 'react';
import {
  Card, Space, Typography, PageHeader, Table, Tag, Badge, Button, Modal, Form, Input, Message, Drawer
} from '@arco-design/web-react';
import {
  IconPlus, IconPlayArrow, IconPause, IconDelete, IconEye
} from '@arco-design/web-react/icon';
import request from '../../../api/request';
import dayjs from 'dayjs';

export default function JobPage() {
  const [data, setData] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [logVisible, setLogVisible] = useState(false);
  const [logs, setLogs] = useState<any[]>([]);
  const [form] = Form.useForm();

  const fetchData = async () => {
    setLoading(true);
    try {
      const res: any = await request.get('/jobs');
      setData(res.data || []);
    } catch (e) {} finally { setLoading(false); }
  };

  useEffect(() => { fetchData(); }, []);

  const handleCreate = async () => {
    const values = await form.validate();
    await request.post('/jobs', values);
    Message.success('创建成功');
    setModalVisible(false);
    form.resetFields();
    fetchData();
  };

  const handleToggle = async (id: number) => {
    await request.put(`/jobs/${id}/toggle`);
    Message.success('状态已切换');
    fetchData();
  };

  const handleRun = async (id: number) => {
    await request.post(`/jobs/${id}/run`);
    Message.success('任务已触发执行');
    fetchData();
  };

  const handleDelete = async (id: number) => {
    await request.delete(`/jobs/${id}`);
    Message.success('已删除');
    fetchData();
  };

  const showLogs = async (jobId: number) => {
    const res: any = await request.get('/job-logs', { params: { jobId, page: 1, pageSize: 50 } });
    setLogs(res.data.list || []);
    setLogVisible(true);
  };

  const columns = [
    { title: '任务名称', dataIndex: 'name', render: (v: string) => <Typography.Text bold>{v}</Typography.Text> },
    { title: 'Cron表达式', dataIndex: 'cronExpression', render: (v: string) => <Tag bordered>{v}</Tag> },
    { title: '处理器', dataIndex: 'handler', render: (v: string) => <Typography.Text copyable>{v}</Typography.Text> },
    {
      title: '状态', dataIndex: 'status', width: 100,
      render: (s: number) => s === 1
        ? <Badge status="processing" text="运行中" />
        : <Badge status="default" text="已暂停" />,
    },
    {
      title: '上次执行', dataIndex: 'lastRunAt', width: 170,
      render: (t: string) => t ? dayjs(t).format('YYYY-MM-DD HH:mm:ss') : <Typography.Text type="secondary">--</Typography.Text>,
    },
    {
      title: '操作', width: 260,
      render: (_: any, record: any) => (
        <Space>
          <Button type="text" size="small" icon={record.status === 1 ? <IconPause /> : <IconPlayArrow />}
            onClick={() => handleToggle(record.id)}>
            {record.status === 1 ? '暂停' : '启动'}
          </Button>
          <Button type="text" size="small" icon={<IconPlayArrow />} onClick={() => handleRun(record.id)}>执行</Button>
          <Button type="text" size="small" icon={<IconEye />} onClick={() => showLogs(record.id)}>日志</Button>
          <Button type="text" size="small" status="danger" icon={<IconDelete />} onClick={() => handleDelete(record.id)} />
        </Space>
      ),
    },
  ];

  const logColumns = [
    { title: '任务名称', dataIndex: 'jobName' },
    {
      title: '状态', dataIndex: 'status', width: 100,
      render: (s: string) => s === 'success' ? <Badge status="success" text="成功" /> : <Badge status="error" text="失败" />,
    },
    { title: '耗时', dataIndex: 'duration', width: 80, render: (d: number) => `${d}ms` },
    { title: '消息', dataIndex: 'message' },
    { title: '时间', dataIndex: 'createdAt', width: 170, render: (t: string) => dayjs(t).format('YYYY-MM-DD HH:mm:ss') },
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader title="定时任务管理" subTitle="调度与管理系统级周期性任务"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: 4 }}
        extra={<Button type="primary" icon={<IconPlus />} onClick={() => setModalVisible(true)}>新建任务</Button>}
      />
      <Card bordered={false}>
        <Table columns={columns} data={data} loading={loading} rowKey="id" border={false} pagination={false} />
      </Card>

      <Modal title="新建定时任务" visible={modalVisible} onCancel={() => setModalVisible(false)} onOk={handleCreate}>
        <Form form={form} layout="vertical">
          <Form.Item label="任务名称" field="name" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item label="Cron 表达式" field="cronExpression" rules={[{ required: true }]}
            extra="例：0 0 * * * (每天零点)"><Input /></Form.Item>
          <Form.Item label="处理器标识" field="handler" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item label="参数 (JSON)" field="params"><Input.TextArea /></Form.Item>
          <Form.Item label="备注" field="remark"><Input.TextArea rows={2} /></Form.Item>
        </Form>
      </Modal>

      <Drawer title="执行日志" visible={logVisible} onOk={() => setLogVisible(false)}
        onCancel={() => setLogVisible(false)} width={800} footer={null}>
        <Table columns={logColumns} data={logs} rowKey="id" border={false} pagination={false} />
      </Drawer>
    </Space>
  );
}
