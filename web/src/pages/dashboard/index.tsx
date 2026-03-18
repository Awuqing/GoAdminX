import { useState, useEffect } from 'react';
import { Card, Grid, Typography, Statistic, Space, PageHeader, Avatar, Spin } from '@arco-design/web-react';
import {
  IconUser, IconUserGroup, IconFile, IconSafe, IconDesktop, IconSend,
  IconCheckCircle, IconClockCircle, IconApps
} from '@arco-design/web-react/icon';
import { useUserStore } from '../../store/user';
import request from '../../api/request';
import dayjs from 'dayjs';

const { Row, Col } = Grid;

export default function Dashboard() {
  const { userInfo, roles } = useUserStore();
  const [stats, setStats] = useState<any>({});
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    (async () => {
      try {
        const res: any = await request.get('/dashboard/stats');
        setStats(res.data || {});
      } catch (e) {}
      setLoading(false);
    })();
  }, []);

  const hour = dayjs().hour();
  const greeting = hour < 12 ? '早安' : hour < 18 ? '午安' : '晚上好';

  const statCards = [
    { icon: <IconUser />, label: '系统用户数', value: stats.users || 0, color: 'arcoblue' },
    { icon: <IconUserGroup />, label: '系统角色数', value: stats.roles || 0, color: 'green' },
    { icon: <IconFile />, label: 'CMS 文章数', value: stats.articles || 0, color: 'orange' },
    { icon: <IconSafe />, label: '工单总数', value: stats.tickets || 0, color: 'red' },
  ];

  const statCards2 = [
    { icon: <IconClockCircle />, label: '待处理工单', value: stats.openTickets || 0, color: 'orangered' },
    { icon: <IconCheckCircle />, label: '待审批流程', value: stats.pendingApprovals || 0, color: 'purple' },
    { icon: <IconApps />, label: '运行中任务', value: stats.activeJobs || 0, color: 'cyan' },
    { icon: <IconDesktop />, label: '工作流定义', value: stats.workflows || 0, color: 'blue' },
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title={`${greeting}，${userInfo?.nickname || '管理员'}`}
        subTitle={`当前角色：${roles.length > 0 ? roles.join(', ') : '未分配'}`}
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: '4px' }}
      />

      <Spin loading={loading} style={{ width: '100%' }}>
        {/* Primary stats */}
        <Row gutter={16}>
          {statCards.map((card, idx) => (
            <Col span={6} key={idx}>
              <Card bordered={false} hoverable>
                <div style={{ display: 'flex', alignItems: 'center' }}>
                  <Avatar style={{ backgroundColor: `var(--color-${card.color}-6)`, marginRight: 16 }} size={48}>
                    {card.icon}
                  </Avatar>
                  <Statistic
                    title={<Typography.Text type="secondary">{card.label}</Typography.Text>}
                    value={card.value}
                    countUp
                  />
                </div>
              </Card>
            </Col>
          ))}
        </Row>

        {/* Secondary stats */}
        <Row gutter={16} style={{ marginTop: 16 }}>
          {statCards2.map((card, idx) => (
            <Col span={6} key={idx}>
              <Card bordered={false} hoverable>
                <div style={{ display: 'flex', alignItems: 'center' }}>
                  <Avatar style={{ backgroundColor: `var(--color-${card.color}-6)`, marginRight: 16 }} size={48}>
                    {card.icon}
                  </Avatar>
                  <Statistic
                    title={<Typography.Text type="secondary">{card.label}</Typography.Text>}
                    value={card.value}
                    countUp
                  />
                </div>
              </Card>
            </Col>
          ))}
        </Row>

        {/* Quick actions */}
        <Row gutter={16} style={{ marginTop: 16 }}>
          <Col span={14}>
            <Card bordered={false} title={<><IconDesktop style={{ marginRight: 8, color: 'rgb(var(--primary-6))' }} />系统信息</>}>
              <Typography.Paragraph>
                <strong>后端引擎：</strong>Go + Gin + GORM<br />
                <strong>前端框架：</strong>React 18 + Arco Design<br />
                <strong>权限模型：</strong>CASBIN RBAC<br />
                <strong>版本：</strong>v3.0.0 (Enterprise Build)
              </Typography.Paragraph>
            </Card>
          </Col>
          <Col span={10}>
            <Card bordered={false} title={<><IconSend style={{ marginRight: 8, color: 'rgb(var(--primary-6))' }} />快捷导航</>}>
              <Space direction="vertical" style={{ width: '100%' }}>
                {[
                  { title: '用户管理', path: '/system/user' },
                  { title: '工单系统', path: '/ticket' },
                  { title: '工作流', path: '/workflow' },
                  { title: '代码生成器', path: '/devtools/codegen' },
                ].map((item, i) => (
                  <Card key={i} hoverable size="small" style={{ cursor: 'pointer' }}
                    onClick={() => window.location.hash = item.path}>
                    <Typography.Text bold>{item.title}</Typography.Text>
                  </Card>
                ))}
              </Space>
            </Card>
          </Col>
        </Row>
      </Spin>
    </Space>
  );
}
