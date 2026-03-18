import { useState, useEffect } from 'react';
import {
  Table, Button, Input, Select, Space, Tag, Message, Popconfirm, Drawer, Card,
  Typography, Descriptions, PageHeader, Badge, Divider
} from '@arco-design/web-react';
import { IconSearch, IconRefresh, IconDelete, IconEye } from '@arco-design/web-react/icon';
import { getOperationLogs, deleteAllLogs } from '../../../api/operationLog';
import dayjs from 'dayjs';

export default function OperationLog() {
  const [data, setData] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [loading, setLoading] = useState(false);
  const [keyword, setKeyword] = useState('');
  const [method, setMethod] = useState('');
  const [drawerVisible, setDrawerVisible] = useState(false);
  const [selectedLog, setSelectedLog] = useState<any>(null);

  const fetchData = async () => {
    setLoading(true);
    try {
      const res: any = await getOperationLogs({ page, pageSize, keyword, method });
      setData(res.data.list || []);
      setTotal(res.data.total || 0);
    } catch (e) {} finally { setLoading(false); }
  };

  useEffect(() => { fetchData(); }, [page, pageSize]);

  const handleClearAll = async () => {
    try {
      await deleteAllLogs();
      Message.success('日志已清空');
      fetchData();
    } catch (e) {}
  };

  const methodColorMap: Record<string, string> = {
    GET: 'green',
    POST: 'arcoblue',
    PUT: 'orangered',
    DELETE: 'red',
    PATCH: 'purple',
  };

  const columns = [
    { title: '操作用户', dataIndex: 'username', width: 120, render: (v: string) => <Typography.Text bold>{v}</Typography.Text> },
    {
      title: '请求方法',
      dataIndex: 'method',
      width: 110,
      render: (m: string) => <Tag bordered color={methodColorMap[m] || 'gray'}>{m}</Tag>,
    },
    { title: '请求路径', dataIndex: 'path', width: 240, render: (v: string) => <Typography.Text copyable>{v}</Typography.Text> },
    {
      title: '响应状态',
      dataIndex: 'status',
      width: 110,
      render: (s: number) => s < 400
        ? <Badge status="success" text={`${s} OK`} />
        : <Badge status="error" text={`${s} ERR`} />,
    },
    {
      title: '耗时',
      dataIndex: 'latency',
      width: 100,
      render: (l: number) => {
        if (l > 1000) return <Typography.Text type="error">{l}ms</Typography.Text>;
        if (l > 300) return <Typography.Text type="warning">{l}ms</Typography.Text>;
        return <Typography.Text type="success">{l}ms</Typography.Text>;
      },
    },
    { title: 'IP地址', dataIndex: 'ip', width: 140, render: (v: string) => <Typography.Text type="secondary">{v}</Typography.Text> },
    {
      title: '操作时间',
      dataIndex: 'createdAt',
      width: 180,
      render: (t: string) => dayjs(t).format('YYYY-MM-DD HH:mm:ss'),
    },
    {
      title: '操作',
      width: 80,
      render: (_: any, record: any) => (
        <Button type="text" size="small" icon={<IconEye />}
          onClick={() => { setSelectedLog(record); setDrawerVisible(true); }}>
          详情
        </Button>
      ),
    },
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title="全链路操作日志"
        subTitle="系统级审计追踪引擎 · 实时记录所有 API 会话交互指纹"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: '4px' }}
        extra={
          <Popconfirm title="警告：此操作将永久抹除全部操作日志且无法恢复，确认执行？" onOk={handleClearAll}>
            <Button status="danger" icon={<IconDelete />}>清空日志</Button>
          </Popconfirm>
        }
      />

      <Card bordered={false}>
        <Space direction="vertical" size="medium" style={{ width: '100%' }}>
          <Space size="medium">
            <Input
              prefix={<IconSearch />}
              placeholder="检索操作员 / 接口路径 / IP 地址..."
              value={keyword}
              onChange={setKeyword}
              onPressEnter={fetchData}
              style={{ width: 320 }}
              allowClear
            />
            <Select placeholder="全部请求方法" value={method} onChange={setMethod} style={{ width: 160 }} allowClear>
              <Select.Option value="">全部</Select.Option>
              {['GET', 'POST', 'PUT', 'DELETE', 'PATCH'].map(m => (
                <Select.Option key={m} value={m}>{m}</Select.Option>
              ))}
            </Select>
            <Button icon={<IconSearch />} type="primary" onClick={fetchData}>精准检索</Button>
            <Button icon={<IconRefresh />} onClick={() => { setKeyword(''); setMethod(''); setPage(1); fetchData(); }}>重置筛选</Button>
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
              onChange: (p, ps) => { setPage(p); setPageSize(ps); },
            }}
            scroll={{ x: 1200 }}
          />
        </Space>
      </Card>

      <Drawer
        title={
          <Space>
            <IconEye style={{ color: 'rgb(var(--primary-6))' }} />
            <Typography.Text bold>审计日志详情</Typography.Text>
          </Space>
        }
        visible={drawerVisible}
        onOk={() => setDrawerVisible(false)}
        onCancel={() => setDrawerVisible(false)}
        width={640}
        footer={null}
      >
        {selectedLog && (
          <Space direction="vertical" size="large" style={{ width: '100%' }}>
            <Descriptions
              column={1}
              colon=" :"
              labelStyle={{ fontWeight: 500, width: 100 }}
              data={[
                { label: '操作用户', value: <Typography.Text bold>{selectedLog.username}</Typography.Text> },
                { label: '请求方法', value: <Tag bordered color={methodColorMap[selectedLog.method]}>{selectedLog.method}</Tag> },
                { label: '请求路径', value: <Typography.Text copyable>{selectedLog.path}</Typography.Text> },
                {
                  label: '状态码',
                  value: selectedLog.status < 400
                    ? <Badge status="success" text={`${selectedLog.status} 成功`} />
                    : <Badge status="error" text={`${selectedLog.status} 异常`} />,
                },
                { label: '耗时', value: `${selectedLog.latency}ms` },
                { label: 'IP地址', value: selectedLog.ip },
                { label: 'User-Agent', value: <Typography.Text type="secondary" style={{ fontSize: 12 }}>{selectedLog.userAgent}</Typography.Text> },
                { label: '操作时间', value: dayjs(selectedLog.createdAt).format('YYYY-MM-DD HH:mm:ss') },
              ]}
            />

            {selectedLog.requestBody && (
              <Card size="small" bordered={false} title={<Typography.Text bold>请求载荷 (Payload)</Typography.Text>}
                style={{ background: 'var(--color-fill-2)', borderRadius: 8 }}>
                <Typography.Paragraph code style={{ whiteSpace: 'pre-wrap', fontSize: 12 }}>
                  {selectedLog.requestBody}
                </Typography.Paragraph>
              </Card>
            )}
            {selectedLog.responseBody && (
              <Card size="small" bordered={false} title={<Typography.Text bold>响应数据 (Response)</Typography.Text>}
                style={{ background: 'var(--color-fill-2)', borderRadius: 8 }}>
                <Typography.Paragraph code style={{ whiteSpace: 'pre-wrap', fontSize: 12 }}>
                  {selectedLog.responseBody}
                </Typography.Paragraph>
              </Card>
            )}
          </Space>
        )}
      </Drawer>
    </Space>
  );
}
