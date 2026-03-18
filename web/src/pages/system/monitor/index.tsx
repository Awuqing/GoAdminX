import { useState, useEffect } from 'react';
import { Card, Grid, Descriptions, Statistic, Typography, Space, Tag, Spin, Progress, PageHeader } from '@arco-design/web-react';
import { getServerInfo } from '../../../api/system';

const { Row, Col } = Grid;

export default function SystemMonitor() {
  const [info, setInfo] = useState<any>(null);
  const [loading, setLoading] = useState(true);

  const fetchInfo = async () => {
    try {
      const res: any = await getServerInfo();
      setInfo(res.data);
    } catch (e) {} finally { setLoading(false); }
  };

  useEffect(() => {
    fetchInfo();
    const timer = setInterval(fetchInfo, 5000); // 每5秒刷新
    return () => clearInterval(timer);
  }, []);

  if (loading || !info) {
    return <Card><Spin tip="持续桥接底层监控探针中..." style={{ display: 'block', textAlign: 'center', padding: 40 }} /></Card>;
  }

  return (
    <Space direction="vertical" size="large" style={{ width: '100%' }}>
      <PageHeader
        title="全链路运行态势感知"
        subTitle="服务端底层资源编排水位与 Goroutine 调度栈矩阵"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: '4px' }}
      />

      {/* Go 运行时 */}
      <Row gutter={16}>
        <Col span={6}><Card bordered={false}><Statistic title="微线程 (Goroutines)" value={info.go?.goroutines || 0} /></Card></Col>
        <Col span={6}><Card bordered={false}><Statistic title="计算算力簇 (CPU Cores)" value={info.go?.cpuNum || 0} /></Card></Col>
        <Col span={6}><Card bordered={false}><Statistic title="编译基座 (Go Version)" value={String(info.go?.version || '-')} groupSeparator={false} /></Card></Col>
        <Col span={6}><Card bordered={false}><Statistic title="集群健康态 (Uptime)" value={String(info.server?.uptime || '-')} groupSeparator={false} /></Card></Col>
      </Row>

      <Row gutter={16}>
        {/* 内存信息 */}
        <Col span={12}>
          <Card title={<Typography.Title heading={6} style={{ margin: 0 }}>内存信息</Typography.Title>}>
            <Space direction="vertical" size="medium" style={{ width: '100%' }}>
              <Row gutter={16}>
                <Col span={12}>
                  <Statistic title="当前分配内存" value={info.memory?.allocMB || 0} suffix="MB" />
                </Col>
                <Col span={12}>
                  <Statistic title="系统占用内存" value={info.memory?.sysMB || 0} suffix="MB" />
                </Col>
              </Row>
              <Descriptions column={1} data={[
                { label: '堆分配', value: `${info.memory?.heapAllocMB || 0} MB` },
                { label: '堆系统', value: `${info.memory?.heapSysMB || 0} MB` },
                { label: '堆空闲', value: `${info.memory?.heapIdleMB || 0} MB` },
                { label: '堆使用', value: `${info.memory?.heapInuseMB || 0} MB` },
                { label: 'GC 次数', value: info.memory?.numGC || 0 },
                { label: '累计分配', value: `${info.memory?.totalAllocMB || 0} MB` },
              ]} />
            </Space>
          </Card>
        </Col>

        {/* 数据库连接池 */}
        <Col span={12}>
          <Card title={<Typography.Title heading={6} style={{ margin: 0 }}>数据库连接池</Typography.Title>}>
            {info.database ? (
              <Space direction="vertical" size="medium" style={{ width: '100%' }}>
                <Row gutter={16}>
                  <Col span={12}>
                    <Statistic title="活跃连接" value={info.database.inUse || 0} />
                  </Col>
                  <Col span={12}>
                    <Statistic title="空闲连接" value={info.database.idle || 0} />
                  </Col>
                </Row>
                <Descriptions column={1} data={[
                  { label: '最大连接数', value: info.database.maxOpenConnections },
                  { label: '当前打开', value: info.database.openConnections },
                  { label: '使用中', value: info.database.inUse },
                  { label: '空闲', value: info.database.idle },
                  { label: '等待次数', value: info.database.waitCount },
                ]} />
              </Space>
            ) : (
              <Typography.Text type="secondary">未获取到数据库信息</Typography.Text>
            )}
          </Card>
        </Col>
      </Row>

      {/* 服务器信息 */}
      <Card title={<Typography.Title heading={6} style={{ margin: 0 }}>服务器信息</Typography.Title>}>
        <Descriptions column={2} data={[
          { label: '操作系统', value: info.go?.goOs || '-' },
          { label: '架构', value: info.go?.goArch || '-' },
          { label: '启动时间', value: info.server?.bootTime || '-' },
          { label: '运行时长', value: info.server?.uptime || '-' },
        ]} />
      </Card>
    </Space>
  );
}
