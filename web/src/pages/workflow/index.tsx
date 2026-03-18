import { useState, useEffect } from 'react';
import {
  Card, Space, Typography, PageHeader, Table, Tag, Badge, Button, Modal, Form, Input,
  Message, Steps, Timeline, Drawer, Select, Grid
} from '@arco-design/web-react';
import { IconPlus, IconCheck, IconClose, IconEye } from '@arco-design/web-react/icon';
import request from '../../api/request';
import dayjs from 'dayjs';

const { Row, Col } = Grid;

export default function WorkflowPage() {
  const [workflows, setWorkflows] = useState<any[]>([]);
  const [instances, setInstances] = useState<any[]>([]);
  const [instTotal, setInstTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [defModal, setDefModal] = useState(false);
  const [startModal, setStartModal] = useState(false);
  const [detailDrawer, setDetailDrawer] = useState(false);
  const [records, setRecords] = useState<any[]>([]);
  const [selectedInstance, setSelectedInstance] = useState<any>(null);
  const [defForm] = Form.useForm();
  const [startForm] = Form.useForm();
  const [approveForm] = Form.useForm();
  const [approveModal, setApproveModal] = useState(false);

  const fetchWorkflows = async () => {
    const res: any = await request.get('/workflows');
    setWorkflows(res.data || []);
  };

  const fetchInstances = async () => {
    setLoading(true);
    try {
      const res: any = await request.get('/workflow-instances', { params: { page: 1, pageSize: 50 } });
      setInstances(res.data.list || []);
      setInstTotal(res.data.total || 0);
    } finally { setLoading(false); }
  };

  useEffect(() => { fetchWorkflows(); fetchInstances(); }, []);

  const handleCreateWorkflow = async () => {
    const values = await defForm.validate();
    await request.post('/workflows', { ...values, stepsJson: values.stepsJson || '[]' });
    Message.success('流程创建成功');
    setDefModal(false);
    defForm.resetFields();
    fetchWorkflows();
  };

  const handleStartWorkflow = async () => {
    const values = await startForm.validate();
    await request.post('/workflow-instances', values);
    Message.success('审批流程已发起');
    setStartModal(false);
    startForm.resetFields();
    fetchInstances();
  };

  const showDetail = async (inst: any) => {
    setSelectedInstance(inst);
    const res: any = await request.get(`/workflow-instances/${inst.id}/records`);
    setRecords(res.data || []);
    setDetailDrawer(true);
  };

  const handleApprove = async () => {
    const values = await approveForm.validate();
    await request.put(`/workflow-instances/${selectedInstance.id}/approve`, values);
    Message.success('审批操作完成');
    setApproveModal(false);
    approveForm.resetFields();
    fetchInstances();
    showDetail(selectedInstance);
  };

  const statusMap: Record<string, { color: string; text: string }> = {
    pending: { color: 'orangered', text: '审批中' },
    approved: { color: 'green', text: '已通过' },
    rejected: { color: 'red', text: '已驳回' },
    cancelled: { color: 'gray', text: '已取消' },
  };

  const instColumns = [
    { title: '流程标题', dataIndex: 'title', render: (v: string) => <Typography.Text bold>{v}</Typography.Text> },
    { title: '当前步骤', dataIndex: 'currentStep', width: 100, render: (v: number) => <Tag bordered color="arcoblue">Step {v}</Tag> },
    {
      title: '状态', dataIndex: 'status', width: 100,
      render: (s: string) => <Tag bordered color={statusMap[s]?.color}>{statusMap[s]?.text || s}</Tag>,
    },
    { title: '发起时间', dataIndex: 'createdAt', width: 170, render: (t: string) => dayjs(t).format('YYYY-MM-DD HH:mm:ss') },
    {
      title: '操作', width: 160,
      render: (_: any, record: any) => (
        <Space>
          <Button type="text" size="small" icon={<IconEye />} onClick={() => showDetail(record)}>详情</Button>
          {record.status === 'pending' && (
            <Button type="text" size="small" status="success" icon={<IconCheck />}
              onClick={() => { setSelectedInstance(record); setApproveModal(true); }}>
              审批
            </Button>
          )}
        </Space>
      ),
    },
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader title="工作流与审批引擎" subTitle="定义流程、发起审批、追踪审批进度"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: 4 }}
        extra={
          <Space>
            <Button onClick={() => setDefModal(true)} icon={<IconPlus />}>定义流程</Button>
            <Button type="primary" onClick={() => setStartModal(true)} icon={<IconPlus />}>发起审批</Button>
          </Space>
        }
      />

      {/* Workflow definitions summary */}
      <Row gutter={16}>
        {workflows.map((wf: any) => (
          <Col span={6} key={wf.id}>
            <Card bordered={false} hoverable>
              <Typography.Text bold>{wf.name}</Typography.Text>
              <br />
              <Typography.Text type="secondary" style={{ fontSize: 12 }}>{wf.description || '暂无描述'}</Typography.Text>
              <div style={{ marginTop: 8 }}>
                <Tag bordered color={wf.status === 1 ? 'green' : 'gray'}>{wf.status === 1 ? '启用' : '停用'}</Tag>
              </div>
            </Card>
          </Col>
        ))}
      </Row>

      {/* Instances table */}
      <Card bordered={false} title={<Typography.Text bold>审批流程实例</Typography.Text>}>
        <Table columns={instColumns} data={instances} loading={loading} rowKey="id" border={false}
          pagination={{ total: instTotal, showTotal: true }} />
      </Card>

      {/* Define workflow modal */}
      <Modal title="定义审批流程" visible={defModal} onCancel={() => setDefModal(false)} onOk={handleCreateWorkflow}>
        <Form form={defForm} layout="vertical">
          <Form.Item label="流程名称" field="name" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item label="描述" field="description"><Input.TextArea rows={2} /></Form.Item>
          <Form.Item label="步骤定义 (JSON 数组)" field="stepsJson"
            extra='例: [{"name":"部门经理审批","role":"editor"},{"name":"总监审批","role":"admin"}]'>
            <Input.TextArea rows={4} />
          </Form.Item>
        </Form>
      </Modal>

      {/* Start workflow modal */}
      <Modal title="发起审批" visible={startModal} onCancel={() => setStartModal(false)} onOk={handleStartWorkflow}>
        <Form form={startForm} layout="vertical">
          <Form.Item label="选择流程" field="workflowId" rules={[{ required: true }]}>
            <Select options={workflows.map((w: any) => ({ label: w.name, value: w.id }))} />
          </Form.Item>
          <Form.Item label="审批标题" field="title" rules={[{ required: true }]}><Input /></Form.Item>
        </Form>
      </Modal>

      {/* Approve modal */}
      <Modal title="审批操作" visible={approveModal} onCancel={() => setApproveModal(false)} onOk={handleApprove}>
        <Form form={approveForm} layout="vertical">
          <Form.Item label="审批动作" field="action" rules={[{ required: true }]}>
            <Select options={[{ label: '通过', value: 'approve' }, { label: '驳回', value: 'reject' }]} />
          </Form.Item>
          <Form.Item label="审批意见" field="comment"><Input.TextArea rows={3} /></Form.Item>
        </Form>
      </Modal>

      {/* Detail drawer */}
      <Drawer title="审批详情" visible={detailDrawer} width={500} footer={null}
        onOk={() => setDetailDrawer(false)} onCancel={() => setDetailDrawer(false)}>
        {selectedInstance && (
          <Space direction="vertical" size="large" style={{ width: '100%' }}>
            <Typography.Title heading={6}>{selectedInstance.title}</Typography.Title>
            <Tag bordered color={statusMap[selectedInstance.status]?.color}>
              {statusMap[selectedInstance.status]?.text}
            </Tag>
            <Typography.Title heading={6} style={{ marginTop: 16 }}>审批时间线</Typography.Title>
            {records.length === 0 ? (
              <Typography.Text type="secondary">暂无审批记录</Typography.Text>
            ) : (
              <Timeline>
                {records.map((r: any, i: number) => (
                  <Timeline.Item key={i}
                    label={dayjs(r.createdAt).format('MM-DD HH:mm')}
                    dotColor={r.action === 'approve' ? 'green' : 'red'}
                  >
                    <Typography.Text bold>Step {r.step}</Typography.Text>
                    <Tag bordered size="small" color={r.action === 'approve' ? 'green' : 'red'} style={{ marginLeft: 8 }}>
                      {r.action === 'approve' ? '通过' : '驳回'}
                    </Tag>
                    {r.comment && <div><Typography.Text type="secondary">{r.comment}</Typography.Text></div>}
                  </Timeline.Item>
                ))}
              </Timeline>
            )}
          </Space>
        )}
      </Drawer>
    </Space>
  );
}
