// 阶段 6-1：admin 入口
//
// React 18 createRoot 挂载；不需要 StrictMode 套娃（antd 5 在 dev 模式双渲染
// 会有警告噪音，路由用 lazy 加载也无需额外严格模式带来的重复请求）。

import { createRoot } from 'react-dom/client';
import App from './App';
import './styles/goadmin.css';

const root = document.getElementById('root');
if (!root) {
  throw new Error('root element missing');
}
createRoot(root).render(<App />);
