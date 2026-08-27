import { readFile, stat } from 'node:fs/promises';
import { resolve } from 'node:path';

const root = resolve(import.meta.dirname, '../../internal/httpapi/static');
const required = ['index.html', 'styles.css', 'app.js'];

for (const name of required) {
  const path = resolve(root, name);
  const info = await stat(path);
  if (!info.isFile() || info.size < 100) {
    throw new Error(`前端资源缺失或内容不足: ${name}`);
  }
}

const html = await readFile(resolve(root, 'index.html'), 'utf8');
const css = await readFile(resolve(root, 'styles.css'), 'utf8');
const script = await readFile(resolve(root, 'app.js'), 'utf8');

if (!html.includes('云边巡航') || !html.includes('/assets/app.js')) {
  throw new Error('入口页面没有连接云边巡航品牌或应用脚本');
}
if (!css.includes('@media(max-width:720px)')) {
  throw new Error('前端缺少移动视口布局');
}
if (!script.includes('/api/v1/dashboard') || !script.includes('confirmRollout')) {
  throw new Error('前端没有连接核心运营流程');
}

console.log('嵌入式前端资源检查通过');
