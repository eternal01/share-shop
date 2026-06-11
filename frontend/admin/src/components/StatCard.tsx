// StatCard —— go-admin 风格的紧凑统计卡
//
// 用法：
//   <StatCard label="用户总数" value={1234} prefix={<UserOutlined />} tone="blue" extra="今日 +5" />
//
// 比 antd Statistic 更紧凑、可定制 icon 背景色块。

import React from 'react';

export type Tone = 'blue' | 'green' | 'orange' | 'red' | 'purple';

export interface StatCardProps {
  label: string;
  value: number | string;
  prefix?: React.ReactNode;
  tone?: Tone;
  extra?: React.ReactNode;
}

export default function StatCard({ label, value, prefix, tone = 'blue', extra }: StatCardProps) {
  return (
    <div className="goadmin-stat">
      <div className={`goadmin-stat__icon goadmin-stat__icon--${tone}`}>{prefix}</div>
      <div className="goadmin-stat__meta">
        <div className="goadmin-stat__label">{label}</div>
        <div className="goadmin-stat__value">{value}</div>
        {extra ? <div className="goadmin-stat__extra">{extra}</div> : null}
      </div>
    </div>
  );
}
