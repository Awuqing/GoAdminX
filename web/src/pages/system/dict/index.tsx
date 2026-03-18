import { useState, useEffect } from 'react';
import {
  Table, Button, Input, Space, Tag, Modal, Form, Select, Message, Popconfirm, Card, Typography, Grid, PageHeader, Badge, Divider, Radio
} from '@arco-design/web-react';
import { IconPlus, IconSearch, IconRefresh, IconEdit, IconDelete } from '@arco-design/web-react/icon';
import { getDictTypes, createDictType, updateDictType, deleteDictType, getDictData, createDictData, updateDictData, deleteDictData } from '../../../api/system';

const { Row, Col } = Grid;
const FormItem = Form.Item;

export default function DictManagement() {
  // 字典类型
  const [types, setTypes] = useState<any[]>([]);
  const [typesTotal, setTypesTotal] = useState(0);
  const [typePage, setTypePage] = useState(1);
  const [typePageSize, setTypePageSize] = useState(10);
  const [typeLoading, setTypeLoading] = useState(false);
  const [typeKeyword, setTypeKeyword] = useState('');
  const [typeModalVisible, setTypeModalVisible] = useState(false);
  const [editingType, setEditingType] = useState<any>(null);
  const [typeForm] = Form.useForm();

  // 字典数据
  const [selectedType, setSelectedType] = useState('');
  const [dataList, setDataList] = useState<any[]>([]);
  const [dataModalVisible, setDataModalVisible] = useState(false);
  const [editingData, setEditingData] = useState<any>(null);
  const [dataForm] = Form.useForm();

  const fetchTypes = async () => {
    setTypeLoading(true);
    try {
      const res: any = await getDictTypes({ page: typePage, pageSize: typePageSize, keyword: typeKeyword });
      setTypes(res.data.list || []);
      setTypesTotal(res.data.total || 0);
    } catch (e) {} finally { setTypeLoading(false); }
  };

  const fetchData = async (dictType: string) => {
    if (!dictType) return;
    try {
      const res: any = await getDictData(dictType);
      setDataList(res.data || []);
    } catch (e) {}
  };

  useEffect(() => { fetchTypes(); }, [typePage, typePageSize]);
  useEffect(() => { if (selectedType) fetchData(selectedType); }, [selectedType]);

  // 类型操作
  const handleCreateType = () => { setEditingType(null); typeForm.resetFields(); typeForm.setFieldsValue({ status: 1 }); setTypeModalVisible(true); };
  const handleEditType = (record: any) => { setEditingType(record); typeForm.setFieldsValue(record); setTypeModalVisible(true); };
  const handleDeleteType = async (id: number) => {
    try { await deleteDictType(id); Message.success('删除成功'); fetchTypes(); } catch (e) {}
  };
  const handleTypeSubmit = async () => {
    try {
      const values = await typeForm.validate();
      if (editingType) { await updateDictType(editingType.id, values); Message.success('更新成功'); }
      else { await createDictType(values); Message.success('创建成功'); }
      setTypeModalVisible(false); fetchTypes();
    } catch (e) {}
  };

  // 数据操作
  const handleCreateData = () => {
    if (!selectedType) { Message.warning('请先选择字典类型'); return; }
    setEditingData(null); dataForm.resetFields(); dataForm.setFieldsValue({ dictType: selectedType, status: 1, dictSort: 0 }); setDataModalVisible(true);
  };
  const handleEditData = (record: any) => { setEditingData(record); dataForm.setFieldsValue(record); setDataModalVisible(true); };
  const handleDeleteData = async (id: number) => {
    try { await deleteDictData(id); Message.success('删除成功'); fetchData(selectedType); } catch (e) {}
  };
  const handleDataSubmit = async () => {
    try {
      const values = await dataForm.validate();
      if (editingData) { await updateDictData(editingData.id, values); Message.success('更新成功'); }
      else { await createDictData(values); Message.success('创建成功'); }
      setDataModalVisible(false); fetchData(selectedType);
    } catch (e) {}
  };

  const typeColumns = [
    { title: '字典模型名', dataIndex: 'dictName', width: 140, render: (v: string) => <Typography.Text bold>{v}</Typography.Text> },
    { title: '全局标识位', dataIndex: 'dictType', width: 160, render: (v: string) => <Tag bordered color="arcoblue">{v}</Tag> },
    { title: '运行态', dataIndex: 'status', width: 100, render: (s: number) => s === 1 ? <Badge status="success" text="正常" /> : <Badge status="error" text="停用" /> },
    { title: '业务解析注脚', dataIndex: 'remark', render: (v: string) => <Typography.Text type="secondary">{v || '-'}</Typography.Text> },
    {
      title: '管控面板', width: 220,
      render: (_: any, record: any) => (
        <Space split={<Divider type="vertical" />}>
          <Button type="text" size="small" onClick={() => { setSelectedType(record.dictType); }}>映射集</Button>
          <Button type="text" size="small" onClick={() => handleEditType(record)}>重设</Button>
          <Popconfirm title="警示：抹除该字典根模型会导致依赖它的前端组件渲染崩溃并且无法找回数据，是否执意执行？" onOk={() => handleDeleteType(record.id)}>
            <Button type="text" size="small" status="danger">抹除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  const dataColumns = [
    { title: 'UI 展现层 (Label)', dataIndex: 'dictLabel', width: 150, render: (v: string) => <Typography.Text bold>{v}</Typography.Text> },
    { title: '数据库底座值 (Value)', dataIndex: 'dictValue', width: 150, render: (v: string) => <Typography.Text code>{v}</Typography.Text> },
    { title: '降序权重', dataIndex: 'dictSort', width: 100 },
    { title: 'Tag 样式投影', dataIndex: 'tagType', width: 120, render: (t: string) => t ? <Tag bordered color={t}>{t}</Tag> : '-' },
    { title: '开关面', dataIndex: 'status', width: 100, render: (s: number) => s === 1 ? <Badge status="success" text="有效" /> : <Badge status="error" text="屏蔽" /> },
    {
      title: '操作', width: 140,
      render: (_: any, record: any) => (
        <Space split={<Divider type="vertical" />}>
          <Button type="text" size="small" onClick={() => handleEditData(record)}>修订</Button>
          <Popconfirm title="确定剥离此枚字典锚点值？" onOk={() => handleDeleteData(record.id)}>
            <Button type="text" size="small" status="danger">剥离</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title="静态数据字典模型"
        subTitle="前端 Select/Tag 联动所需的动态 KV 映射中枢"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: '4px' }}
      />
      
      <Row gutter={16}>
        <Col span={12}>
          <Card
            bordered={false}
            title={<Typography.Title heading={6} style={{ margin: 0 }}>根字典模型容器 (Dict Type)</Typography.Title>}
            extra={<Button type="primary" icon={<IconPlus />} size="small" onClick={handleCreateType}>建模新字典参数</Button>}
          >
            <Space direction="vertical" size="medium" style={{ width: '100%' }}>
              <Space>
                <Input prefix={<IconSearch />} placeholder="嗅探根字典名称 / 业务标识" value={typeKeyword}
                  onChange={setTypeKeyword} onPressEnter={fetchTypes} style={{ width: 240 }} allowClear />
                <Button icon={<IconSearch />} type="primary" size="small" onClick={fetchTypes}>穿过索引源过滤</Button>
              </Space>
              <Table columns={typeColumns} data={types} loading={typeLoading} rowKey="id" border={false} stripe size="small" hover
                pagination={{ current: typePage, pageSize: typePageSize, total: typesTotal, showTotal: true, simple: true,
                  onChange: (p, ps) => { setTypePage(p); setTypePageSize(ps); }}} />
            </Space>
          </Card>
        </Col>
        
        <Col span={12}>
          <Card
            bordered={false}
            title={<Typography.Title heading={6} style={{ margin: 0 }}>{selectedType ? `[${selectedType}] 直属映射子级集` : '选择左侧任一根模型展开观测'}</Typography.Title>}
            extra={<Button type="primary" icon={<IconPlus />} size="small" onClick={handleCreateData} disabled={!selectedType}>下发锚点值</Button>}
          >
            {selectedType ? (
              <Table columns={dataColumns} data={dataList} rowKey="id" border={false} stripe size="small" pagination={false} hover />
            ) : (
              <div style={{ textAlign: 'center', padding: '100px 0', color: 'var(--color-text-3)' }}>
                请先在左侧界面的体系中圈定【映射集】基准字典
              </div>
            )}
          </Card>
        </Col>
      </Row>

      {/* 字典类型 Modal */}
      <Modal title={editingType ? '改写字典类型边界' : '开辟新域字典模型'} visible={typeModalVisible}
        onOk={handleTypeSubmit} onCancel={() => setTypeModalVisible(false)} style={{ width: 480 }}>
        <Form form={typeForm} layout="vertical">
          <FormItem label="人类易读标识名" field="dictName" rules={[{ required: true }]}><Input placeholder="诸如系统登录反馈态" /></FormItem>
          <FormItem label="业务应用层特征键 (TypeKey)" field="dictType" rules={[{ required: true }]} disabled={!!editingType} extra="与前端 Enum 和 API 入参强绑定"><Input placeholder="如: sys_login_status" /></FormItem>
          <FormItem label="挂载启停开关" field="status">
            <Radio.Group type="button">
              <Radio value={1}>🟢 激活全链路支持</Radio>
              <Radio value={2}>🔴 切断该域访问</Radio>
            </Radio.Group>
          </FormItem>
          <FormItem label="防呆批注" field="remark"><Input.TextArea placeholder="用作在日后交接时的说明注解..." /></FormItem>
        </Form>
      </Modal>

      {/* 字典数据子值 Modal */}
      <Modal title={editingData ? '修剪锚点值' : '下发附属锚点基站'} visible={dataModalVisible}
        onOk={handleDataSubmit} onCancel={() => setDataModalVisible(false)} style={{ width: 480 }}>
        <Form form={dataForm} layout="vertical">
          <FormItem label="宿主体系层" field="dictType"><Input disabled style={{ backgroundColor: 'var(--color-fill-2)' }} /></FormItem>
          <FormItem label="前端映射文案 (Label)" field="dictLabel" rules={[{ required: true }]}><Input placeholder="向 User 展示的字样" /></FormItem>
          <FormItem label="持久层映射参数 (Value)" field="dictValue" rules={[{ required: true }]}><Input placeholder="落库的核心数值码" /></FormItem>
          <FormItem label="界面渲染排位 (Sort)" field="dictSort"><Input type="number" /></FormItem>
          <FormItem label="色彩规范附着 (Tag Type)" field="tagType" extra="可不填，指定该选项将会令其在表格列中呈现彩色 Tag">
            <Select allowClear placeholder="建议遵从 Arco Design 色系">
              <Select.Option value="success">💚 Success (绿)</Select.Option>
              <Select.Option value="warning">💛 Warning (黄)</Select.Option>
              <Select.Option value="danger">❤️ Danger (红)</Select.Option>
              <Select.Option value="arcoblue">💙 ArcoBlue (蓝)</Select.Option>
            </Select>
          </FormItem>
          <FormItem label="启停状态锁" field="status">
            <Radio.Group type="button">
              <Radio value={1}>🟢 高可用挂载</Radio>
              <Radio value={2}>🔴 安全屏蔽锁定</Radio>
            </Radio.Group>
          </FormItem>
        </Form>
      </Modal>
    </Space>
  );
}
