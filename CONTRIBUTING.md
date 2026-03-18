# Contributing to GoAdminX

感谢你对 GoAdminX 的关注！欢迎提交 Issue 和 Pull Request。

## 开发环境

| 工具 | 版本 |
|------|------|
| Go | 1.22+ |
| Node.js | 18+ |
| npm | 9+ |

## 开发流程

1. **Fork** 本仓库并克隆到本地
2. 创建功能分支：`git checkout -b feature/your-feature`
3. 开发并确保编译通过：
   ```bash
   # 后端
   cd server && go build ./...

   # 前端
   cd web && npm run build
   ```
4. 提交变更：`git commit -m "feat: add your feature"`
5. 推送分支：`git push origin feature/your-feature`
6. 创建 Pull Request

## Commit 规范

使用 [Conventional Commits](https://www.conventionalcommits.org/) 格式：

| 前缀 | 说明 |
|------|------|
| `feat:` | 新功能 |
| `fix:` | Bug 修复 |
| `docs:` | 文档变更 |
| `style:` | 代码格式（不影响逻辑） |
| `refactor:` | 重构 |
| `perf:` | 性能优化 |
| `test:` | 测试相关 |
| `chore:` | 构建/工具变更 |

## 目录规范

- 后端新增 API → `server/api/` + 在 `server/initialize/router.go` 注册路由
- 后端新增模型 → `server/model/` + 在 `server/initialize/db.go` AutoMigrate
- 前端新增页面 → `web/src/pages/<module>/index.tsx`
- 前端新增 API → `web/src/api/`

## 代码风格

- **Go**: 遵循 `gofmt` 和 `go vet`
- **TypeScript/React**: 遵循项目 ESLint 配置
- 组件优先使用 Arco Design 官方组件，避免引入额外 UI 库

## Issue 指南

- 使用对应的 Issue 模板
- Bug 报告请附上复现步骤和环境信息
- Feature 请求请描述使用场景

## License

提交代码即表示你同意将代码以 [MIT License](LICENSE) 授权。
