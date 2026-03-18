import { useState, useEffect } from 'react';
import { Card, Table, Button, Space, Tag, Input, Select, Message, Modal, Form, PageHeader, Badge, Typography, Grid, Drawer, Divider, Upload } from '@arco-design/web-react';
import { IconPlus, IconEdit, IconDelete, IconEye, IconSave, IconUpload } from '@arco-design/web-react/icon';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import request from '../../../api/request';
import dayjs from 'dayjs';

const { Row, Col } = Grid;

const statusMap: Record<number, { text: string; badge: 'success' | 'warning' | 'default' | 'processing' }> = {
  1: { text: '草稿', badge: 'default' },
  4: { text: '待审核', badge: 'processing' },
  2: { text: '已发布', badge: 'success' },
  3: { text: '已下架', badge: 'warning' },
};

export default function CmsArticlePage() {
  const [data, setData] = useState([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [keyword, setKeyword] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('');
  const [editorVisible, setEditorVisible] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [previewMode, setPreviewMode] = useState(false);
  const [categories, setCategories] = useState<any[]>([]);
  const [tags, setTags] = useState<any[]>([]);
  const [form] = Form.useForm();

  const fetchData = async (p = page) => {
    setLoading(true);
    try {
      const params: any = { page: p, pageSize: 10 };
      if (keyword) params.keyword = keyword;
      if (statusFilter) params.status = statusFilter;
      const res: any = await request.get('/cms/articles', { params });
      setData(res.data?.list || []);
      setTotal(res.data?.total || 0);
    } finally { setLoading(false); }
  };

  const fetchMeta = async () => {
    try {
      const [catRes, tagRes]: any[] = await Promise.all([
        request.get('/cms/categories'),
        request.get('/cms/tags'),
      ]);
      setCategories(catRes.data || []);
      setTags(tagRes.data || []);
    } catch (e) {}
  };

  useEffect(() => { fetchData(); fetchMeta(); }, []);

  const handleDelete = (id: number) => {
    Modal.confirm({
      title: '确认删除', content: '删除文章后不可恢复',
      onOk: async () => { await request.delete(`/cms/articles/${id}`); Message.success('删除成功'); fetchData(); },
    });
  };

  const handlePublish = async (id: number, status: number) => {
    await request.put(`/cms/articles/${id}/publish`, { status });
    Message.success('操作成功');
    fetchData();
  };

  const openEditor = async (id?: number) => {
    form.resetFields();
    setPreviewMode(false);
    if (id) {
      setEditingId(id);
      const res: any = await request.get(`/cms/articles/${id}`);
      const a = res.data;
      form.setFieldsValue({
        title: a.title, summary: a.summary, content: a.content,
        cover: a.cover, categoryId: a.categoryId,
        tagIds: a.tags?.map((t: any) => t.id) || [], status: a.status,
      });
    } else {
      setEditingId(null);
      form.setFieldsValue({ status: 1 });
    }
    setEditorVisible(true);
  };

  const handleSave = async () => {
    const values = await form.validate();
    if (editingId) {
      await request.put(`/cms/articles/${editingId}`, values);
      Message.success('更新成功');
    } else {
      await request.post('/cms/articles', values);
      Message.success('创建成功');
    }
    setEditorVisible(false);
    fetchData();
  };

  const flattenCats = (cats: any[], prefix = ''): any[] => {
    let result: any[] = [];
    for (const cat of cats) {
      result.push({ label: prefix + cat.name, value: cat.id });
      if (cat.children?.length) result = result.concat(flattenCats(cat.children, prefix + '  '));
    }
    return result;
  };

  const contentValue = Form.useWatch('content', form) || '';

  const columns = [
    { title: '文章标题', dataIndex: 'title', width: 260, render: (v: string) => <Typography.Text bold ellipsis={{ showTooltip: true, rows: 1 }}>{v}</Typography.Text> },
    { title: '分类', dataIndex: 'category', width: 100, render: (c: any) => c?.name ? <Tag bordered size="small">{c.name}</Tag> : '-' },
    { title: '标签', dataIndex: 'tags', width: 160, render: (t: any[]) => t?.map((tag: any) => <Tag key={tag.id} color={tag.color || 'arcoblue'} bordered size="small" style={{ marginRight: 4 }}>{tag.name}</Tag>) },
    { title: 'PV', dataIndex: 'viewCount', width: 60 },
    { title: '状态', dataIndex: 'status', width: 100, render: (v: number) => <Badge status={statusMap[v]?.badge || 'default'} text={statusMap[v]?.text || '未知'} /> },
    { title: '时间', dataIndex: 'createdAt', width: 150, render: (t: string) => dayjs(t).format('YYYY-MM-DD HH:mm') },
    {
      title: '操作', width: 280, render: (_: unknown, record: any) => (
        <Space split={<Divider type="vertical" />} size={0}>
          {record.status === 1 && <Button type="text" size="small" onClick={() => handlePublish(record.id, 4)}>提审</Button>}
          {record.status === 4 && <Button type="text" size="small" status="success" onClick={() => handlePublish(record.id, 2)}>通过</Button>}
          {record.status === 4 && <Button type="text" size="small" status="danger" onClick={() => handlePublish(record.id, 1)}>打回</Button>}
          {record.status === 2 && <Button type="text" status="warning" size="small" onClick={() => handlePublish(record.id, 3)}>下架</Button>}
          {record.status === 3 && <Button type="text" size="small" onClick={() => handlePublish(record.id, 1)}>恢复</Button>}
          <Button type="text" size="small" icon={<IconEdit />} onClick={() => openEditor(record.id)}>编辑</Button>
          <Button type="text" status="danger" size="small" icon={<IconDelete />} onClick={() => handleDelete(record.id)} />
        </Space>
      ),
    },
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title="内容发布引擎"
        subTitle="管理文章全生命周期：草稿 → 待审核 → 已发布 → 已下架"
        extra={<Button type="primary" icon={<IconPlus />} onClick={() => openEditor()}>撰写文章</Button>}
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: '4px' }}
      />
      <Card bordered={false}>
        <div style={{ padding: '12px 0', borderBottom: '1px solid var(--color-border)', marginBottom: 16 }}>
          <Space size="large">
            <Input.Search placeholder="搜索文章..." value={keyword} onChange={setKeyword}
              onSearch={() => { setPage(1); fetchData(1); }} style={{ width: 240 }} />
            <Select placeholder="全部状态" allowClear value={statusFilter}
              onChange={(v) => { setStatusFilter(v || ''); setPage(1); fetchData(1); }}
              options={[
                { label: '草稿', value: '1' }, { label: '待审核', value: '4' },
                { label: '已发布', value: '2' }, { label: '已下架', value: '3' },
              ]} style={{ width: 130 }} />
          </Space>
        </div>
        <Table rowKey="id" columns={columns} data={data} loading={loading} border={false}
          pagination={{ total, current: page, pageSize: 10, onChange: (p) => { setPage(p); fetchData(p); }, showTotal: true }} />
      </Card>

      {/* Article Editor Drawer */}
      <Drawer
        title={editingId ? '编辑文章' : '撰写新文章'}
        visible={editorVisible}
        width={1000}
        onCancel={() => setEditorVisible(false)}
        footer={
          <div style={{ display: 'flex', justifyContent: 'space-between', width: '100%' }}>
            <Button icon={previewMode ? <IconEdit /> : <IconEye />} onClick={() => setPreviewMode(!previewMode)}>
              {previewMode ? '编辑模式' : '预览模式'}
            </Button>
            <Space>
              <Button onClick={() => setEditorVisible(false)}>取消</Button>
              <Button type="primary" icon={<IconSave />} onClick={handleSave}>保存</Button>
            </Space>
          </div>
        }
      >
        <Form form={form} layout="vertical">
          <Row gutter={16}>
            <Col span={16}>
              <Form.Item label="文章标题" field="title" rules={[{ required: true, message: '请输入标题' }]}>
                <Input placeholder="请输入文章标题" />
              </Form.Item>
            </Col>
            <Col span={8}>
              <Form.Item label="状态" field="status">
                <Select options={[
                  { label: '草稿', value: 1 }, { label: '提交审核', value: 4 }, { label: '直接发布', value: 2 },
                ]} />
              </Form.Item>
            </Col>
          </Row>
          <Form.Item label="摘要" field="summary">
            <Input.TextArea rows={2} placeholder="文章摘要（可选）" />
          </Form.Item>

          {previewMode ? (
            <div style={{ marginBottom: 16 }}>
              <Typography.Text bold style={{ display: 'block', marginBottom: 8 }}>Markdown 预览</Typography.Text>
              <Card bordered style={{ background: 'var(--color-fill-1)', minHeight: 300, padding: 16, overflow: 'auto' }}>
                <div className="markdown-body">
                  <ReactMarkdown remarkPlugins={[remarkGfm]}>
                    {contentValue}
                  </ReactMarkdown>
                </div>
              </Card>
            </div>
          ) : (
            <Form.Item label="正文内容 (Markdown)" field="content">
              <Input.TextArea
                rows={18}
                placeholder={'# 标题\n\n## 二级标题\n\n正文内容，支持 **加粗**、*斜体*、`代码`、表格、链接等完整 Markdown 语法。\n\n| 列1 | 列2 |\n|------|------|\n| 数据 | 数据 |\n\n```js\nconsole.log("Hello")\n```'}
                style={{ fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace', fontSize: 13, lineHeight: 1.6 }}
              />
            </Form.Item>
          )}

          <Row gutter={16}>
            <Col span={8}>
              <Form.Item label="所属分类" field="categoryId">
                <Select placeholder="选择分类" allowClear options={flattenCats(categories)} />
              </Form.Item>
            </Col>
            <Col span={8}>
              <Form.Item label="标签" field="tagIds">
                <Select mode="multiple" placeholder="选择标签" allowClear
                  options={tags.map((t: any) => ({ label: t.name, value: t.id }))} />
              </Form.Item>
            </Col>
            <Col span={8}>
              <Form.Item label="封面图" field="cover">
                <Space direction="vertical" style={{ width: '100%' }}>
                  <Upload
                    action="/api/v1/upload"
                    accept="image/*"
                    showUploadList={false}
                    headers={{ Authorization: `Bearer ${localStorage.getItem('token') || ''}` }}
                    onChange={(_, file) => {
                      if (file.status === 'done') {
                        const url = (file.response as any)?.data?.url;
                        if (url) form.setFieldValue('cover', url);
                        Message.success('封面已上传');
                      }
                    }}
                  >
                    <Button icon={<IconUpload />} size="small">上传封面图</Button>
                  </Upload>
                  <Input placeholder="或直接输入图片 URL" value={form.getFieldValue('cover')} onChange={(v) => form.setFieldValue('cover', v)} />
                </Space>
              </Form.Item>
            </Col>
          </Row>
        </Form>
      </Drawer>
    </Space>
  );
}
