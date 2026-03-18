import { useState, useEffect } from 'react';
import { Card, Form, Input, Button, Message, Avatar, Space, Typography, Descriptions, Grid, Divider, PageHeader, Badge, Tag, Upload } from '@arco-design/web-react';
import { IconUser, IconLock, IconPhone, IconEmail, IconEdit, IconSafe, IconCamera } from '@arco-design/web-react/icon';
import { getProfile, updateProfile } from '../../api/system';
import { changePassword } from '../../api/auth';
import { useUserStore } from '../../store/user';

const { Row, Col } = Grid;
const FormItem = Form.Item;

export default function Profile() {
  const { userInfo, fetchUserInfo } = useUserStore();
  const [profileForm] = Form.useForm();
  const [passwordForm] = Form.useForm();
  const [profileData, setProfileData] = useState<any>(null);
  const [loading, setLoading] = useState(false);

  const fetchProfile = async () => {
    try {
      const res: any = await getProfile();
      setProfileData(res.data);
      profileForm.setFieldsValue({
        nickname: res.data.nickname,
        email: res.data.email,
        phone: res.data.phone,
      });
    } catch (e) {}
  };

  useEffect(() => { fetchProfile(); }, []);

  const handleUpdateProfile = async () => {
    setLoading(true);
    try {
      const values = await profileForm.validate();
      await updateProfile(values);
      Message.success('个人信息更新成功');
      fetchUserInfo();
    } catch (e) {} finally { setLoading(false); }
  };

  const handleChangePassword = async () => {
    try {
      const values = await passwordForm.validate();
      if (values.newPassword !== values.confirmPassword) {
        Message.error('两次输入的密码不一致');
        return;
      }
      await changePassword({ oldPassword: values.oldPassword, newPassword: values.newPassword });
      Message.success('密码修改成功，请重新登录');
      passwordForm.resetFields();
    } catch (e) {}
  };

  const avatarColors = ['#3491FA', '#00B42A', '#F77234', '#165DFF', '#722ED1'];
  const nameChar = userInfo?.nickname?.[0] || userInfo?.username?.[0] || 'A';
  const avatarBg = avatarColors[nameChar.charCodeAt(0) % avatarColors.length];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title="个人中心"
        subTitle="安全管理您的账号信息、密码凭据及个性化设置"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: '4px' }}
      />

      <Row gutter={20}>
        {/* Left: Profile Card */}
        <Col span={7}>
          <Card bordered={false} style={{ textAlign: 'center' }}>
            <div style={{ padding: '28px 0 20px' }}>
              <Upload
                action="/api/v1/upload"
                accept="image/*"
                showUploadList={false}
                headers={{ Authorization: `Bearer ${localStorage.getItem('token') || ''}` }}
                onChange={(_, file) => {
                  if (file.status === 'done') {
                    Message.success('头像已更新');
                  }
                }}
              >
                <div style={{ position: 'relative', display: 'inline-block', cursor: 'pointer' }}>
                  <Avatar size={88} style={{
                    backgroundColor: avatarBg,
                    fontSize: 36,
                    fontWeight: 600,
                    boxShadow: '0 4px 12px rgba(0,0,0,0.12)',
                  }}>
                    {nameChar}
                  </Avatar>
                  <div style={{
                    position: 'absolute', bottom: 0, right: 0,
                    width: 28, height: 28, borderRadius: '50%',
                    background: 'rgb(var(--primary-6))', display: 'flex',
                    alignItems: 'center', justifyContent: 'center',
                    border: '2px solid #fff',
                  }}>
                    <IconCamera style={{ color: '#fff', fontSize: 14 }} />
                  </div>
                </div>
              </Upload>
              <Typography.Title heading={5} style={{ marginTop: 16, marginBottom: 2 }}>
                {profileData?.nickname || userInfo?.nickname || '管理员'}
              </Typography.Title>
              <Typography.Text type="secondary" style={{ fontSize: 13 }}>
                @{profileData?.username || userInfo?.username}
              </Typography.Text>

              <div style={{ margin: '16px 0 0' }}>
                {profileData?.roles?.map((r: any, i: number) => (
                  <Tag key={i} bordered color="arcoblue" style={{ marginBottom: 4, marginRight: 4 }}>
                    {r.roleName}
                  </Tag>
                )) || <Tag bordered color="gray">系统管理员</Tag>}
              </div>
            </div>

            <Divider style={{ margin: '12px 0' }} />

            {profileData && (
              <Descriptions
                column={1}
                colon=" :"
                labelStyle={{ fontWeight: 500, color: 'var(--color-text-2)' }}
                data={[
                  { label: '用户名', value: profileData.username },
                  { label: '昵称', value: profileData.nickname || '-' },
                  { label: '邮箱', value: profileData.email || '-' },
                  { label: '手机号', value: profileData.phone || '-' },
                  { label: '所属部门', value: profileData.department?.deptName || '-' },
                ]}
              />
            )}
          </Card>
        </Col>

        {/* Right: Edit Forms */}
        <Col span={17}>
          <Space direction="vertical" size="large" style={{ width: '100%' }}>
            {/* Basic Info */}
            <Card
              bordered={false}
              title={
                <Space>
                  <IconEdit style={{ color: 'rgb(var(--primary-6))' }} />
                  <Typography.Text bold style={{ fontSize: 15 }}>基本信息</Typography.Text>
                </Space>
              }
            >
              <Form form={profileForm} layout="vertical" style={{ maxWidth: 520 }}>
                <Row gutter={24}>
                  <Col span={12}>
                    <FormItem label="昵称" field="nickname">
                      <Input placeholder="您在系统中的显示名称" prefix={<IconUser />} />
                    </FormItem>
                  </Col>
                  <Col span={12}>
                    <FormItem label="邮箱" field="email">
                      <Input placeholder="工作联络邮箱" prefix={<IconEmail />} />
                    </FormItem>
                  </Col>
                  <Col span={12}>
                    <FormItem label="手机号" field="phone">
                      <Input placeholder="用于安全验证通知" prefix={<IconPhone />} />
                    </FormItem>
                  </Col>
                </Row>
                <FormItem>
                  <Button type="primary" onClick={handleUpdateProfile} loading={loading}>
                    保存个人信息
                  </Button>
                </FormItem>
              </Form>
            </Card>

            {/* Change Password */}
            <Card
              bordered={false}
              title={
                <Space>
                  <IconLock style={{ color: 'rgb(var(--warning-6))' }} />
                  <Typography.Text bold style={{ fontSize: 15 }}>安全凭据</Typography.Text>
                </Space>
              }
            >
              <Form form={passwordForm} layout="vertical" style={{ maxWidth: 520 }}>
                <Row gutter={24}>
                  <Col span={24}>
                    <FormItem label="当前密码" field="oldPassword" rules={[{ required: true, message: '请输入当前密码以验证身份' }]}>
                      <Input.Password placeholder="为确保安全，请先验证当前凭据" />
                    </FormItem>
                  </Col>
                  <Col span={12}>
                    <FormItem label="新密码" field="newPassword" rules={[{ required: true, message: '请输入新密码' }, { minLength: 6, message: '密码至少6位' }]}>
                      <Input.Password placeholder="建议8位以上混合字符" />
                    </FormItem>
                  </Col>
                  <Col span={12}>
                    <FormItem label="确认密码" field="confirmPassword" rules={[{ required: true, message: '请确认新密码' }]}>
                      <Input.Password placeholder="再次输入以确认一致" />
                    </FormItem>
                  </Col>
                </Row>
                <FormItem>
                  <Button type="primary" status="warning" onClick={handleChangePassword}>
                    更新安全凭据
                  </Button>
                </FormItem>
              </Form>
            </Card>
          </Space>
        </Col>
      </Row>
    </Space>
  );
}
