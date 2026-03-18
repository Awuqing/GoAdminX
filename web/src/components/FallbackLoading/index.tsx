import React from 'react';
import { Spin } from '@arco-design/web-react';

export default function FallbackLoading() {
  return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%', minHeight: '300px' }}>
      <Spin size={32} tip="模块加载中..." />
    </div>
  );
}
