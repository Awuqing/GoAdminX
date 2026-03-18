import { useState, useEffect } from 'react';
import {
  Card, Space, Typography, PageHeader, Table, Tag, Badge, Button, Tabs, List, Empty, Message
} from '@arco-design/web-react';
import {
  IconNotification, IconCheck, IconDelete
} from '@arco-design/web-react/icon';
import request from '../../../api/request';
import dayjs from 'dayjs';

const typeMap: Record<string, { label: string; color: string }> = {
  system: { label: '系统公告', color: 'arcoblue' },
  personal: { label: '个人消息', color: 'green' },
  todo: { label: '待办提醒', color: 'orangered' },
};

export default function NotificationPage() {
  const [data, setData] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [unread, setUnread] = useState(0);
  const [loading, setLoading] = useState(false);
  const [activeTab, setActiveTab] = useState('');

  const fetchData = async () => {
    setLoading(true);
    try {
      const res: any = await request.get('/notifications', { params: { type: activeTab, page: 1, pageSize: 50 } });
      setData(res.data.list || []);
      setTotal(res.data.total || 0);
      setUnread(res.data.unread || 0);
    } catch (e) {} finally { setLoading(false); }
  };

  useEffect(() => { fetchData(); }, [activeTab]);

  const handleMarkRead = async (id: number) => {
    await request.put(`/notifications/${id}/read`);
    fetchData();
  };

  const handleMarkAllRead = async () => {
    await request.put('/notifications/read-all');
    Message.success('全部已标记已读');
    fetchData();
  };

  const handleDelete = async (id: number) => {
    await request.delete(`/notifications/${id}`);
    Message.success('已删除');
    fetchData();
  };

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title="通知消息中心"
        subTitle={`共 ${total} 条通知，${unread} 条未读`}
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: 4 }}
        extra={
          <Button type="primary" onClick={handleMarkAllRead} icon={<IconCheck />}>
            全部已读
          </Button>
        }
      />
      <Card bordered={false}>
        <Tabs activeTab={activeTab} onChange={setActiveTab} type="capsule">
          <Tabs.TabPane key="" title="全部" />
          <Tabs.TabPane key="system" title="系统公告" />
          <Tabs.TabPane key="personal" title="个人消息" />
          <Tabs.TabPane key="todo" title="待办提醒" />
        </Tabs>

        {data.length === 0 ? (
          <Empty description="暂无通知" style={{ padding: '60px 0' }} />
        ) : (
          <List
            loading={loading}
            dataSource={data}
            render={(item: any) => (
              <List.Item
                key={item.id}
                style={{
                  padding: '16px 0',
                  opacity: item.isRead ? 0.6 : 1,
                }}
                actions={[
                  !item.isRead && (
                    <Button key="read" type="text" size="small" icon={<IconCheck />} onClick={() => handleMarkRead(item.id)}>
                      已读
                    </Button>
                  ),
                  <Button key="del" type="text" size="small" status="danger" icon={<IconDelete />} onClick={() => handleDelete(item.id)} />,
                ].filter(Boolean)}
              >
                <List.Item.Meta
                  avatar={
                    <Badge dot={!item.isRead}>
                      <IconNotification style={{ fontSize: 20, color: 'rgb(var(--primary-6))' }} />
                    </Badge>
                  }
                  title={
                    <Space>
                      <Typography.Text bold={!item.isRead}>{item.title}</Typography.Text>
                      <Tag bordered size="small" color={typeMap[item.type]?.color || 'gray'}>
                        {typeMap[item.type]?.label || item.type}
                      </Tag>
                    </Space>
                  }
                  description={
                    <Space direction="vertical" size={4}>
                      <Typography.Text type="secondary">{item.content}</Typography.Text>
                      <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                        {dayjs(item.createdAt).format('YYYY-MM-DD HH:mm:ss')}
                      </Typography.Text>
                    </Space>
                  }
                />
              </List.Item>
            )}
          />
        )}
      </Card>
    </Space>
  );
}
