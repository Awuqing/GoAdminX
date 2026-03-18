import { useState } from 'react';
import {
  Card, Space, Typography, PageHeader, Steps, Table, Button, Select, Checkbox, Form, Input,
  Message, Tabs, Tag, Empty, Spin
} from '@arco-design/web-react';
import { IconCode, IconList, IconEye, IconDownload } from '@arco-design/web-react/icon';
import request from '../../../api/request';

const Step = Steps.Step;

interface Column {
  name: string;
  type: string;
  comment: string;
  label: string;
  inTable: boolean;
  inForm: boolean;
  inSearch: boolean;
  required: boolean;
  formType: string;
}

export default function CodegenPage() {
  const [current, setCurrent] = useState(0);
  const [tables, setTables] = useState<string[]>([]);
  const [selectedTable, setSelectedTable] = useState('');
  const [columns, setColumns] = useState<Column[]>([]);
  const [loading, setLoading] = useState(false);
  const [generating, setGenerating] = useState(false);
  const [generatedCode, setGeneratedCode] = useState<any>(null);

  // Step 1: Fetch tables
  const fetchTables = async () => {
    setLoading(true);
    try {
      const res: any = await request.get('/codegen/tables');
      setTables(res.data || []);
    } finally { setLoading(false); }
  };

  // Step 1: Select table and fetch columns
  const handleSelectTable = async (tableName: string) => {
    setSelectedTable(tableName);
    setLoading(true);
    try {
      const res: any = await request.get(`/codegen/tables/${tableName}/columns`);
      const cols = (res.data || []).map((c: any) => ({
        ...c,
        label: c.comment || c.name,
        inTable: true,
        inForm: !['id', 'created_at', 'updated_at', 'deleted_at'].includes(c.name),
        inSearch: false,
        required: false,
        formType: 'input',
      }));
      setColumns(cols);
      setCurrent(1);
    } finally { setLoading(false); }
  };

  // Step 3: Generate code
  const handleGenerate = async () => {
    setGenerating(true);
    try {
      const res: any = await request.post('/codegen/generate', {
        tableName: selectedTable,
        columns,
      });
      setGeneratedCode(res.data);
      setCurrent(2);
    } catch (e) {
      Message.error('生成失败');
    } finally { setGenerating(false); }
  };

  // Column config table
  const configColumns = [
    { title: '字段名', dataIndex: 'name', width: 130, render: (v: string) => <Typography.Text copyable>{v}</Typography.Text> },
    { title: '类型', dataIndex: 'type', width: 100, render: (v: string) => <Tag bordered size="small">{v}</Tag> },
    {
      title: '显示标签', dataIndex: 'label', width: 140,
      render: (v: string, _: any, idx: number) => (
        <Input size="small" value={v} onChange={(val) => {
          const newCols = [...columns];
          newCols[idx].label = val;
          setColumns(newCols);
        }} />
      ),
    },
    {
      title: '列表显示', dataIndex: 'inTable', width: 80,
      render: (v: boolean, _: any, idx: number) => (
        <Checkbox checked={v} onChange={(checked) => {
          const newCols = [...columns];
          newCols[idx].inTable = checked;
          setColumns(newCols);
        }} />
      ),
    },
    {
      title: '表单显示', dataIndex: 'inForm', width: 80,
      render: (v: boolean, _: any, idx: number) => (
        <Checkbox checked={v} onChange={(checked) => {
          const newCols = [...columns];
          newCols[idx].inForm = checked;
          setColumns(newCols);
        }} />
      ),
    },
    {
      title: '必填', dataIndex: 'required', width: 60,
      render: (v: boolean, _: any, idx: number) => (
        <Checkbox checked={v} onChange={(checked) => {
          const newCols = [...columns];
          newCols[idx].required = checked;
          setColumns(newCols);
        }} />
      ),
    },
    {
      title: '表单类型', dataIndex: 'formType', width: 120,
      render: (v: string, _: any, idx: number) => (
        <Select size="small" value={v} onChange={(val) => {
          const newCols = [...columns];
          newCols[idx].formType = val;
          setColumns(newCols);
        }} options={[
          { label: '文本框', value: 'input' },
          { label: '数字框', value: 'number' },
          { label: '下拉选', value: 'select' },
          { label: '开关', value: 'switch' },
          { label: '多行文本', value: 'textarea' },
          { label: '日期', value: 'date' },
        ]} />
      ),
    },
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader title="可视化代码生成器" subTitle="从数据表结构一键生成后端模型、API 和前端页面代码"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: 4 }} />

      <Card bordered={false}>
        <Steps current={current + 1} style={{ marginBottom: 24 }}>
          <Step title="选择数据表" description="选择要生成代码的数据库表" />
          <Step title="配置字段" description="控制每个字段的行为" />
          <Step title="预览与下载" description="查看并获取生成的代码" />
        </Steps>

        {/* Step 1: Select Table */}
        {current === 0 && (
          <Spin loading={loading}>
            {tables.length === 0 ? (
              <div style={{ textAlign: 'center', padding: '40px' }}>
                <Button type="primary" icon={<IconList />} onClick={fetchTables}>加载数据库表</Button>
              </div>
            ) : (
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 12 }}>
                {tables.map((t) => (
                  <Card key={t} hoverable bordered style={{ width: 200, cursor: 'pointer' }}
                    onClick={() => handleSelectTable(t)}>
                    <Typography.Text bold>{t}</Typography.Text>
                  </Card>
                ))}
              </div>
            )}
          </Spin>
        )}

        {/* Step 2: Configure Columns */}
        {current === 1 && (
          <Space direction="vertical" size="medium" style={{ width: '100%' }}>
            <Typography.Text>
              当前表：<Tag bordered color="arcoblue">{selectedTable}</Tag>，共 {columns.length} 个字段
            </Typography.Text>
            <Table columns={configColumns} data={columns} rowKey="name" border={false} pagination={false} />
            <Space>
              <Button onClick={() => setCurrent(0)}>上一步</Button>
              <Button type="primary" loading={generating} onClick={handleGenerate} icon={<IconCode />}>
                生成代码
              </Button>
            </Space>
          </Space>
        )}

        {/* Step 3: Preview */}
        {current === 2 && generatedCode && (
          <Space direction="vertical" size="medium" style={{ width: '100%' }}>
            <Tabs type="capsule">
              <Tabs.TabPane key="model" title="Go Model">
                <Card bordered={false} style={{ background: 'var(--color-fill-2)', borderRadius: 8 }}>
                  <pre style={{ whiteSpace: 'pre-wrap', fontSize: 13, fontFamily: 'monospace' }}>
                    {generatedCode.model}
                  </pre>
                </Card>
              </Tabs.TabPane>
              <Tabs.TabPane key="api" title="Go API">
                <Card bordered={false} style={{ background: 'var(--color-fill-2)', borderRadius: 8 }}>
                  <pre style={{ whiteSpace: 'pre-wrap', fontSize: 13, fontFamily: 'monospace' }}>
                    {generatedCode.api}
                  </pre>
                </Card>
              </Tabs.TabPane>
              <Tabs.TabPane key="tsx" title="React Page (.tsx)">
                <Card bordered={false} style={{ background: 'var(--color-fill-2)', borderRadius: 8 }}>
                  <pre style={{ whiteSpace: 'pre-wrap', fontSize: 13, fontFamily: 'monospace' }}>
                    {generatedCode.tsx}
                  </pre>
                </Card>
              </Tabs.TabPane>
            </Tabs>
            <Space>
              <Button onClick={() => setCurrent(1)}>返回配置</Button>
              <Button onClick={() => setCurrent(0)}>重新选表</Button>
              <Button type="primary" icon={<IconCode />} onClick={async () => {
                try {
                  const files = [];
                  if (generatedCode.model) files.push({ path: `server/model/${selectedTable}.go`, content: generatedCode.model });
                  if (generatedCode.api) files.push({ path: `server/api/${selectedTable}.go`, content: generatedCode.api });
                  if (generatedCode.tsx) files.push({ path: `web/src/pages/${selectedTable}/index.tsx`, content: generatedCode.tsx });
                  await request.post('/codegen/write', { files });
                  Message.success(`已写入 ${files.length} 个文件到项目`);
                } catch (e) {
                  Message.error('写入失败');
                }
              }}>写入项目</Button>
            </Space>
          </Space>
        )}
      </Card>
    </Space>
  );
}
