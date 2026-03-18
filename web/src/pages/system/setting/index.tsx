import { useState, useEffect, useRef } from 'react';
import {
  Card, Form, Input, InputNumber, Switch, Select, Button, Space, Typography,
  PageHeader, Divider, Message, Menu, Grid, Spin
} from '@arco-design/web-react';
import {
  IconSettings, IconLock, IconDesktop, IconSave, IconStorage, IconLanguage
} from '@arco-design/web-react/icon';
import request from '../../../api/request';

const FormItem = Form.Item;
const { Row, Col } = Grid;

const menuSections = [
  { key: 'site', label: '站点基础配置', icon: <IconDesktop /> },
  { key: 'security', label: '安全与合规策略', icon: <IconLock /> },
  { key: 'storage', label: '存储与上传', icon: <IconStorage /> },
  { key: 'interaction', label: '交互体系定义', icon: <IconLanguage /> },
];

export default function SystemSettingPage() {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [activeKey, setActiveKey] = useState('site');
  const sectionRefs = useRef<Record<string, HTMLDivElement | null>>({});

  const fetchConfigs = async () => {
    setLoading(true);
    try {
      const res: any = await request.get('/system/configs');
      const data = res.data || {};
      form.setFieldsValue({
        site_name: data.site_name || '',
        site_subtitle: data.site_subtitle || '',
        site_footer: data.site_footer || '',
        login_captcha_enabled: data.login_captcha_enabled === 'true',
        register_enabled: data.register_enabled === 'true',
        login_max_retry: parseInt(data.login_max_retry || '5', 10),
        password_min_length: parseInt(data.password_min_length || '6', 10),
        password_expire_days: parseInt(data.password_expire_days || '0', 10),
        upload_max_size: parseInt(data.upload_max_size || '10', 10),
        upload_allowed_types: data.upload_allowed_types || '',
        notify_sound_enabled: data.notify_sound_enabled === 'true',
        default_language: data.default_language || 'zh-CN',
      });
    } catch (e) {
      Message.error('获取配置失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchConfigs(); }, []);

  const handleSave = async () => {
    setSaving(true);
    try {
      const values = await form.validate();
      const payload: Record<string, string> = {
        site_name: values.site_name || '',
        site_subtitle: values.site_subtitle || '',
        site_footer: values.site_footer || '',
        login_captcha_enabled: String(values.login_captcha_enabled || false),
        register_enabled: String(values.register_enabled || false),
        login_max_retry: String(values.login_max_retry || 5),
        password_min_length: String(values.password_min_length || 6),
        password_expire_days: String(values.password_expire_days || 0),
        upload_max_size: String(values.upload_max_size || 10),
        upload_allowed_types: values.upload_allowed_types || '',
        notify_sound_enabled: String(values.notify_sound_enabled || false),
        default_language: values.default_language || 'zh-CN',
      };
      await request.put('/system/configs', payload);
      Message.success('系统配置已全局保存');
    } catch (e) {
      Message.error('保存失败');
    } finally {
      setSaving(false);
    }
  };

  const scrollToSection = (key: string) => {
    setActiveKey(key);
    const el = sectionRefs.current[key];
    if (el) {
      el.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }
  };

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title="全域系统配置中心"
        subTitle="统一管理系统运行参数、安全策略与交互体验设置"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: 4 }}
      />

      <Spin loading={loading} style={{ width: '100%' }}>
        <Row gutter={20}>
          {/* Left: anchor menu */}
          <Col span={5}>
            <Card bordered={false} bodyStyle={{ padding: '8px 0' }}>
              <Menu
                selectedKeys={[activeKey]}
                onClickMenuItem={(key) => scrollToSection(key)}
                style={{ border: 'none' }}
              >
                {menuSections.map((s) => (
                  <Menu.Item key={s.key}>
                    {s.icon}
                    <span style={{ marginLeft: 8 }}>{s.label}</span>
                  </Menu.Item>
                ))}
              </Menu>
            </Card>
          </Col>

          {/* Right: form sections */}
          <Col span={19}>
            <Form form={form} layout="vertical" style={{ maxWidth: 700 }}>
              {/* Site Config */}
              <div ref={(el) => { sectionRefs.current['site'] = el; }}>
                <Card bordered={false} style={{ marginBottom: 20 }}>
                  <Typography.Title heading={6} style={{ marginTop: 0 }}>
                    <IconDesktop style={{ marginRight: 8, color: 'rgb(var(--primary-6))' }} />
                    站点基础配置
                  </Typography.Title>
                  <Typography.Text type="secondary" style={{ display: 'block', marginBottom: 20 }}>
                    配置系统的基础展示信息，修改后将全局生效。
                  </Typography.Text>

                  <Row gutter={24}>
                    <Col span={12}>
                      <FormItem label="系统名称" field="site_name" rules={[{ required: true }]}>
                        <Input placeholder="如：GoAdminX" />
                      </FormItem>
                    </Col>
                    <Col span={12}>
                      <FormItem label="副标语" field="site_subtitle">
                        <Input placeholder="如：Enterprise Platform" />
                      </FormItem>
                    </Col>
                    <Col span={24}>
                      <FormItem label="页脚版权信息" field="site_footer">
                        <Input placeholder="显示在系统底部的版权文案" />
                      </FormItem>
                    </Col>
                  </Row>
                </Card>
              </div>

              {/* Security Config */}
              <div ref={(el) => { sectionRefs.current['security'] = el; }}>
                <Card bordered={false} style={{ marginBottom: 20 }}>
                  <Typography.Title heading={6} style={{ marginTop: 0 }}>
                    <IconLock style={{ marginRight: 8, color: 'rgb(var(--warning-6))' }} />
                    安全与合规策略
                  </Typography.Title>
                  <Typography.Text type="secondary" style={{ display: 'block', marginBottom: 20 }}>
                    控制登录安全、注册准入与密码强度等安全相关参数。
                  </Typography.Text>

                  <Row gutter={24}>
                    <Col span={12}>
                      <FormItem label="开放新用户注册" field="register_enabled" triggerPropName="checked">
                        <Switch checkedText="开启" uncheckedText="关闭" />
                      </FormItem>
                    </Col>
                    <Col span={12}>
                      <FormItem label="登录验证码" field="login_captcha_enabled" triggerPropName="checked">
                        <Switch checkedText="开启" uncheckedText="关闭" />
                      </FormItem>
                    </Col>
                    <Col span={12}>
                      <FormItem label="登录失败冻结次数" field="login_max_retry"
                        extra="连续输错密码达到该次数后临时冻结账号">
                        <InputNumber min={1} max={20} style={{ width: '100%' }} />
                      </FormItem>
                    </Col>
                    <Col span={12}>
                      <FormItem label="密码最小长度" field="password_min_length">
                        <InputNumber min={4} max={32} style={{ width: '100%' }} />
                      </FormItem>
                    </Col>
                    <Col span={12}>
                      <FormItem label="密码过期天数" field="password_expire_days"
                        extra="设为 0 表示密码永不过期">
                        <InputNumber min={0} max={365} style={{ width: '100%' }} />
                      </FormItem>
                    </Col>
                  </Row>
                </Card>
              </div>

              {/* Storage Config */}
              <div ref={(el) => { sectionRefs.current['storage'] = el; }}>
                <Card bordered={false} style={{ marginBottom: 20 }}>
                  <Typography.Title heading={6} style={{ marginTop: 0 }}>
                    <IconStorage style={{ marginRight: 8, color: 'rgb(var(--success-6))' }} />
                    存储与上传
                  </Typography.Title>
                  <Typography.Text type="secondary" style={{ display: 'block', marginBottom: 20 }}>
                    控制文件上传的大小限制与允许的文件格式。
                  </Typography.Text>

                  <Row gutter={24}>
                    <Col span={12}>
                      <FormItem label="上传大小限制 (MB)" field="upload_max_size">
                        <InputNumber min={1} max={100} style={{ width: '100%' }} />
                      </FormItem>
                    </Col>
                    <Col span={24}>
                      <FormItem label="允许上传类型" field="upload_allowed_types"
                        extra="多个类型用英文逗号分隔，如 jpg,png,pdf">
                        <Input placeholder="jpg,jpeg,png,gif,pdf,doc,docx" />
                      </FormItem>
                    </Col>
                  </Row>
                </Card>
              </div>

              {/* Interaction Config */}
              <div ref={(el) => { sectionRefs.current['interaction'] = el; }}>
                <Card bordered={false} style={{ marginBottom: 20 }}>
                  <Typography.Title heading={6} style={{ marginTop: 0 }}>
                    <IconLanguage style={{ marginRight: 8, color: 'rgb(var(--arcoblue-6, var(--primary-6)))' }} />
                    交互体系定义
                  </Typography.Title>
                  <Typography.Text type="secondary" style={{ display: 'block', marginBottom: 20 }}>
                    系统全局交互行为与多语言偏好设置。
                  </Typography.Text>

                  <Row gutter={24}>
                    <Col span={12}>
                      <FormItem label="系统音效提示" field="notify_sound_enabled" triggerPropName="checked">
                        <Switch checkedText="开启" uncheckedText="关闭" />
                      </FormItem>
                    </Col>
                    <Col span={12}>
                      <FormItem label="系统默认语言" field="default_language">
                        <Select options={[
                          { label: '简体中文 (zh-CN)', value: 'zh-CN' },
                          { label: 'English (en-US)', value: 'en-US' },
                          { label: '日本語 (ja-JP)', value: 'ja-JP' },
                        ]} />
                      </FormItem>
                    </Col>
                  </Row>
                </Card>
              </div>
            </Form>

            {/* Sticky Save Bar */}
            <Card bordered={false} style={{
              position: 'sticky',
              bottom: 0,
              borderRadius: '4px 4px 0 0',
              boxShadow: '0 -2px 8px rgba(0,0,0,0.06)',
              zIndex: 10,
            }}>
              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 12 }}>
                <Button onClick={() => fetchConfigs()}>重置</Button>
                <Button type="primary" icon={<IconSave />} loading={saving} onClick={handleSave}>
                  保存全部配置
                </Button>
              </div>
            </Card>
          </Col>
        </Row>
      </Spin>
    </Space>
  );
}
