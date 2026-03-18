import { Button, Result } from '@arco-design/web-react';
import { useNavigate } from 'react-router-dom';

export default function Error404() {
  const navigate = useNavigate();
  return (
    <Result
      status="404"
      title="404"
      subTitle="抱歉，您访问的页面不存在"
      extra={<Button type="primary" onClick={() => navigate('/dashboard')}>返回首页</Button>}
    />
  );
}
