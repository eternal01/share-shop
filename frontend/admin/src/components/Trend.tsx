// Trend —— 极简柱图（用 antd Card 内置 + 假数据 + CSS 绘制）
//
// 不依赖 @ant-design/plots（避免拉入 ~600KB），改成 100% 纯 CSS 柱图。
// 7 天订单数，柱条等高 12px、颜色 #1677ff。

export interface TrendProps {
  /** 数据点：[{ label, value }] */
  data: Array<{ label: string; value: number }>;
  /** 柱条颜色（默认 #1677ff） */
  color?: string;
}

export default function Trend({ data, color = '#1677ff' }: TrendProps) {
  const max = Math.max(1, ...data.map((d) => d.value));
  return (
    <div style={{ display: 'flex', alignItems: 'flex-end', gap: 12, height: 120, padding: '8px 0' }}>
      {data.map((d) => {
        const h = Math.max(2, Math.round((d.value / max) * 100));
        return (
          <div key={d.label} style={{ flex: 1, display: 'flex', flexDirection: 'column', alignItems: 'center' }}>
            <div
              title={`${d.label}: ${d.value}`}
              style={{
                width: '100%',
                height: `${h}%`,
                minHeight: 2,
                background: color,
                borderRadius: 2,
                transition: 'height 0.3s',
              }}
            />
            <div style={{ fontSize: 11, color: '#999', marginTop: 4 }}>{d.label}</div>
            <div style={{ fontSize: 11, color: '#1f1f1f', fontWeight: 500 }}>{d.value}</div>
          </div>
        );
      })}
    </div>
  );
}
