import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Form, Input, Button, Checkbox, Message, Card, Typography, Space, Layout
} from '@arco-design/web-react';
import { IconUser, IconLock, IconSafe } from '@arco-design/web-react/icon';
import { login } from '../../api/auth';
import { useUserStore } from '../../store/user';

const FormItem = Form.Item;

export default function Login() {
  const navigate = useNavigate();
  const { setToken } = useUserStore();
  const [loading, setLoading] = useState(false);
  const [form] = Form.useForm();

  const handleSubmit = async (values: { username: string; password: string }) => {
    setLoading(true);
    try {
      const res: any = await login(values);
      setToken(res.data.token);
      Message.success('登录成功');
      navigate('/dashboard');
    } catch (error: any) {
      Message.error(error?.message || '登录失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Layout style={{ height: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center', background: 'var(--color-bg-1)' }}>
      <Card style={{ width: 400 }} bordered>
        <Space direction="vertical" size="large" style={{ width: '100%' }}>
          <div style={{ textAlign: 'center' }}>
            <Typography.Title heading={3} style={{ marginBottom: 4, display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 8 }}>
              <IconSafe style={{ color: 'rgb(var(--primary-6))' }} /> Admin System
            </Typography.Title>
            <Typography.Text type="secondary">
              企业级中后台服务平台
            </Typography.Text>
          </div>

          <Form
            form={form}
            layout="vertical"
            onSubmit={handleSubmit}
            initialValues={{ username: 'admin', password: 'admin123' }}
            autoComplete="off"
          >
            <FormItem field="username" rules={[{ required: true, message: '请输入用户名' }]}>
              <Input
                prefix={<IconUser />}
                placeholder="用户名"
                size="large"
                id="login-username"
              />
            </FormItem>
            <FormItem field="password" rules={[{ required: true, message: '请输入密码' }]}>
              <Input.Password
                prefix={<IconLock />}
                placeholder="密码"
                size="large"
                id="login-password"
              />
            </FormItem>
            <FormItem>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <Checkbox>记住密码</Checkbox>
                <Typography.Text type="primary" style={{ cursor: 'pointer', fontSize: 13 }}>
                  忘记密码？
                </Typography.Text>
              </div>
            </FormItem>
            <FormItem>
              <Button
                type="primary"
                htmlType="submit"
                loading={loading}
                long
                size="large"
                id="login-submit-btn"
              >
                登 录
              </Button>
            </FormItem>
          </Form>

          <Typography.Text type="secondary" style={{ textAlign: 'center', display: 'block', fontSize: 12 }}>
            默认账号: admin &nbsp;|&nbsp; 密码: admin123
          </Typography.Text>
        </Space>
      </Card>
    </Layout>
  );
}
