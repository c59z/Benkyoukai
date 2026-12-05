# Vue 3 + Vite

This template should help get you started developing with Vue 3 in Vite. The template uses Vue 3 `<script setup>` SFCs, check out the [script setup docs](https://v3.vuejs.org/api/sfc-script-setup.html#sfc-script-setup) to learn more.

## Recommended IDE Setup

- [VS Code](https://code.visualstudio.com/) + [Vue - Official](https://marketplace.visualstudio.com/items?itemName=Vue.volar) (previously Volar) and disable Vetur

## E2E 测试

先在仓库根目录运行 `start.cmd` 启动本地 Docker 环境。然后在本 Vue 目录执行：

```powershell
npm ci --registry=https://registry.npmjs.org --replace-registry-host=always
npx playwright install chromium
npm run test:e2e
```

测试使用真实的本地 Vue/Go/MySQL/Redis 服务（`http://localhost:5173`），会生成独立的临时账号和测试文章，结束时仅清理此次测试的数据。失败时可在 `test-results` 中查看 Playwright trace。
