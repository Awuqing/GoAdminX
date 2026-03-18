import { useState, useEffect } from 'react';
import {
  Table, Button, Space, Tag, Modal, Form, Input, InputNumber, Select, Message, Popconfirm, Card, Typography, PageHeader, Badge, Divider, Radio
} from '@arco-design/web-react';
import { IconPlus, IconEdit, IconDelete } from '@arco-design/web-react/icon';
import { getDepartmentTree, createDepartment, updateDepartment, deleteDepartment } from '../../../api/department';
import PermissionButton from '../../../components/PermissionButton';

const FormItem = Form.Item;

export default function DepartmentManagement() {
  const [data, setData] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingDept, setEditingDept] = useState<any>(null);
  const [flatDepts, setFlatDepts] = useState<any[]>([]);
  const [form] = Form.useForm();

  const fetchData = async () => {
    setLoading(true);
    try {
      const res: any = await getDepartmentTree();
      setData(res.data || []);
      setFlatDepts(flattenDepts(res.data || []));
    } catch (e) {} finally { setLoading(false); }
  };

  const flattenDepts = (depts: any[], result: any[] = []): any[] => {
    depts.forEach((d: any) => {
      result.push(d);
      if (d.children) flattenDepts(d.children, result);
    });
    return result;
  };

  useEffect(() => { fetchData(); }, []);

  const handleCreate = (parentId = 0) => {
    setEditingDept(null);
    form.resetFields();
    form.setFieldsValue({ parentId, status: 1, sort: 0 });
    setModalVisible(true);
  };

  const handleEdit = (record: any) => {
    setEditingDept(record);
    form.setFieldsValue(record);
    setModalVisible(true);
  };

  const handleDelete = async (id: number) => {
    try {
      await deleteDepartment(id);
      Message.success('删除成功');
      fetchData();
    } catch (e) {}
  };

  const handleSubmit = async () => {
    try {
      const values = await form.validate();
      if (editingDept) {
        await updateDepartment(editingDept.id, values);
        Message.success('更新成功');
      } else {
        await createDepartment(values);
        Message.success('创建成功');
      }
      setModalVisible(false);
      fetchData();
    } catch (e) {}
  };

  const columns = [
    { 
      title: '运营域部门节点', 
      dataIndex: 'deptName', 
      width: 260, 
      render: (v: string, record: any) => (
        <Space size="medium">
          {record.parentId === 0 ? <Badge color="arcoblue" text="中枢" /> : <Badge color="cyan" text="分支" />}
          <Typography.Text bold>{v}</Typography.Text>
        </Space>
      ) 
    },
    { title: '主责负责人', dataIndex: 'leader', width: 140 },
    { title: '办公分机/手机', dataIndex: 'phone', width: 150 },
    { title: '外部邮箱', dataIndex: 'email', width: 200, render: (v: string) => <Typography.Text type="secondary">{v || '-'}</Typography.Text> },
    { title: '展示权重', dataIndex: 'sort', width: 100 },
    {
      title: '业务存续态',
      dataIndex: 'status',
      width: 120,
      render: (status: number) => (
        status === 1 ? <Badge status="success" text="正常运营" /> : <Badge status="error" text="已锁闭" />
      ),
    },
    {
      title: '机构治理',
      width: 200,
      render: (_: any, record: any) => (
        <Space split={<Divider type="vertical" />}>
          <PermissionButton permission="sys:dept:create" type="text" size="small"
            onClick={() => handleCreate(record.id)}>
            细分子域
          </PermissionButton>
          <PermissionButton permission="sys:dept:update" type="text" size="small"
            onClick={() => handleEdit(record)}>
            参数重制
          </PermissionButton>
          <Popconfirm title="警示：销毁实体部门节点会波及其下所有子单元建制，确定连根拔出吗？" onOk={() => handleDelete(record.id)}>
            <PermissionButton permission="sys:dept:delete" type="text" size="small" status="danger">
              裁撤
            </PermissionButton>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title="内部企业组织结构"
        subTitle="梳理企业的管理汇报线与跨业务域协同阵列"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: '4px' }}
        extra={
          <PermissionButton permission="sys:dept:create" type="primary" icon={<IconPlus />} onClick={() => handleCreate()}>
            建立顶级建制单元
          </PermissionButton>
        }
      />
      
      <Card bordered={false}>
        <Table columns={columns} data={data} loading={loading} rowKey="id" border={false} stripe hover
          childrenColumnName="children" pagination={false} defaultExpandAllRows scroll={{ x: 1300 }} />
      </Card>

      <Modal title={editingDept ? '修正部门体系' : '部署新办公协同单元'} visible={modalVisible}
        onOk={handleSubmit} onCancel={() => setModalVisible(false)} style={{ width: 620 }}>
        <Form form={form} layout="vertical">
          <FormItem label="从属上级建制" field="parentId">
            <Select placeholder="根节点运营中心" allowClear showSearch>
              <Select.Option value={0}>[无上级 - 集团直属总部机构]</Select.Option>
              {flatDepts.map((d: any) => (
                <Select.Option key={d.id} value={d.id}>{d.deptName}</Select.Option>
              ))}
            </Select>
          </FormItem>
          <FormItem label="直属部门全称" field="deptName" rules={[{ required: true, message: '请使用正规且明确的中文指代' }]}>
            <Input placeholder="例如：商业智能战略孵化中心" />
          </FormItem>
          <FormItem label="中心主理人 (Owner)" field="leader"><Input placeholder="建议填写花名或内部唯一 ID" /></FormItem>
          <FormItem label="联络矩阵 (手机)" field="phone"><Input placeholder="紧急沟通联系路径" /></FormItem>
          <FormItem label="协同收发室 (邮箱)" field="email"><Input placeholder="公共邮筒通道：ex@company.com" /></FormItem>
          <FormItem label="展示优先级" field="sort"><InputNumber placeholder="0~999 前端展示索引权值" min={0} /></FormItem>
          <FormItem label="建制启停存续态" field="status">
            <Radio.Group type="button">
              <Radio value={1}>🟢 挂牌运营</Radio>
              <Radio value={2}>🔴 停止接收分配</Radio>
            </Radio.Group>
          </FormItem>
        </Form>
      </Modal>
    </Space>
  );
}
