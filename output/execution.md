# lp-345 处方智能审核引擎（rxcheck）执行验证报告

- **项目编号**：lp-345
- **项目路径**：`/Users/gaobo/repositories/gitlab/评审项目/0-1代码生成提示词/golang-改编提示词/医疗健康主题项目提示词/lp-345`
- **类型**：纯后端 API 服务（Go 1.22 + Gin + GORM + PostgreSQL + Redis Stream + MinIO）
- **验证时间**：2026-08-17 02:35 ~ 02:45（Asia/Shanghai）
- **启动命令**：`docker compose up -d --build`（构建后端镜像 rxcheck-backend）

## 端口

| 服务 | 容器内端口 | 宿主机端口 |
| --- | --- | --- |
| backend | 8080 | 19945 |
| db (PostgreSQL 16) | 5432 | 44018 |
| redis (Redis 7) | 6379 | 46318 |
| minio (MinIO) | 9000 | 47020 |

## docker compose ps（全部 healthy）

```
NAME              IMAGE                                      STATUS                    PORTS
rxcheck-backend   rxcheck-backend                            Up 11 seconds (healthy)   0.0.0.0:19945->8080/tcp
rxcheck-db        postgres:16-alpine                         Up 23 seconds (healthy)   0.0.0.0:44018->5432/tcp
rxcheck-minio     minio/minio:RELEASE.2024-08-17T01-24-54Z   Up 23 seconds (healthy)   0.0.0.0:47020->9000/tcp
rxcheck-redis     redis:7-alpine                             Up 23 seconds (healthy)   0.0.0.0:46318->6379/tcp
```

`docker compose config --quiet` 通过（中文目录名下无报错）。

## curl 接口冒烟清单（方法 / 路径 / 状态码）

| # | 方法 | 路径 | 状态码 | 说明 |
| --- | --- | --- | --- | --- |
| 1 | GET | /healthz | 200 | 健康检查 |
| 2 | POST | /api/v1/auth/login | 200 | 管理员登录，返回 JWT |
| 3 | POST | /api/v1/auth/register | 200 | 注册医生账号 dr_li |
| 4 | GET | /api/v1/drugs | 401 | 无认证拒绝 |
| 5 | GET | /api/v1/drugs（X-API-Key） | 200 | API Key 双认证通过 |
| 6 | GET | /api/v1/drugs | 200 | 药品列表 total=8（种子数据） |
| 7 | POST | /api/v1/prescriptions | 200 | JSON 处方接收，异步审核后 status=warned（赖诺普利×阿司匹林中风险相互作用 + 阿司匹林适应症不符） |
| 8 | GET | /api/v1/prescriptions/1 | 200 | 处方详情（含明细与报告） |
| 9 | GET | /api/v1/prescriptions/1/report | 200 | 审核报告，rule_types=[indication, interaction]，risk=medium |
| 10 | POST | /api/v1/prescriptions/1/override | 200 | 医生强制通过，status=overridden，原因已记录 |
| 11 | POST | /api/v1/prescriptions | 200 | XML 处方接收，format=xml，审核后 status=rejected（青霉素过敏禁忌 critical） |
| 12 | GET | /api/v1/prescriptions?page=1&page_size=10 | 200 | 处方列表 total=2 |
| 13 | GET | /api/v1/reports | 200 | 报告列表 total=2 |
| 14 | GET | /api/v1/stats/overview | 200 | 统计概览（by_status 正确） |
| 15 | POST | /api/v1/users | 200 | 管理员创建药师 ph_zhou |
| 16 | GET | /api/v1/interactions | 200 | 相互作用规则 total=5 |
| 17 | GET | /api/v1/audit-logs | 200 | 审计日志列表（LOGIN/REGISTER/SUBMIT/OVERRIDE/CREATE） |
| 18 | POST | /api/v1/prescriptions/2/report/export | 200 | 报告快照导出 MinIO，返回 object 与预签名 URL |
| 19 | GET | /swagger/index.html | 200 | Swagger UI 页面 |
| 20 | GET | /swagger/doc.json | 200 | OpenAPI 3.0 定义 |

### 补充边界验证

| 方法 | 路径 | 状态码 | 说明 |
| --- | --- | --- | --- |
| POST | /api/v1/drugs（医生角色） | 403 | RBAC 拒绝非管理员写药品库 |
| POST | /api/v1/auth/login（错误密码） | 401 | 密码错误拒绝 |
| POST | /api/v1/prescriptions/1/review | 409 | 已强制通过处方不可重复审核（CodePrescriptionLocked） |
| POST | /api/v1/prescriptions/2/override | 409 | 拒绝类处方不可强制通过（CodeOverrideNotAllowed） |

## 浏览器验证

纯后端项目，使用内置 Playwright（非外部 Chrome）打开 Swagger 文档页：

- URL：`http://localhost:19945/swagger/index.html`
- 结果：页面正常渲染「处方智能审核引擎 API 1.0.0 OAS 3.0」标题与全部接口定义；`/swagger/doc.json` 返回 200。
- 截图：`output/swagger.png`（1280x720）
- 控制台仅有 favicon 404 的无害提示。

## 工程化自检

- `go build ./...` ✅、`go vet ./...` ✅、`go test ./...` ✅（service/repository 表驱动单元测试全绿，覆盖五大审核规则、登录、强制通过状态机）
- 核心实体 5 个（User/Drug/InteractionRule/Prescription/ReviewReport），全部贯穿 model→dto→repository→service→handler→router→constants
- 核心 API ≥6 个，`GET /prescriptions/:id/report` 与 `GET /prescriptions/:id` 复用 `PrescriptionRepository.FindByID`，`POST /:id/review` 与异步审核复用 `ReviewService.ReviewPrescription`
- 横切关注点：API Key + JWT 双认证 + RBAC（`middleware/api_key.go`、`middleware/dual_auth.go`、`middleware/auth.go`、`middleware/rbac.go`、`util/jwt.go`）、审计日志 + 请求追踪（`middleware/request_id.go`、`middleware/audit.go`、`util/app_error.go`）、限流（`middleware/rate_limit.go`）
- 共享枚举 5 组（风险等级/审核状态/规则类型/用户角色/实体状态），README 已列全部出现位置
- 异步队列：Redis Stream（`queue/review_queue.go`、`worker/review_worker.go`），冒烟中处方提交返回 pending_review 后由 worker 异步流转到终态
- 并发安全：状态流转使用 `SELECT ... FOR UPDATE`（GORM `clause.Locking`，SQLite 测试环境自动跳过）

## 修复过程摘要

1. go.mod 初版被工具链写成 go 1.25.1，改为 `go 1.22` 并固定 `github.com/rogpeppe/go-internal` 至 v1.12.0（v1.16.0 要求 go≥1.25），确保 golang:1.22-alpine 镜像可构建。
2. 修复 GORM `Create` 自动保存 has-many 关联导致 `review_items.id` 唯一键冲突（插入报告/处方明细时先置空关联再手动插入）。
3. `doctor_id` 外键在 doctor_id=0 时插入失败，改为 `*uint` 可空并从操作人 Claims 写入。
4. XML 原始报文写入 jsonb 列报 `invalid input syntax for type json`，`raw_payload` 改为 text 列。
5. MinIO 控制台端口 47021 与其他项目容器冲突，取消控制台宿主机映射（仅容器内 9001）。
6. go:embed 不允许 `../` 路径，swagger.json 内嵌副本移至 `internal/router/swagger.json`（`api/swagger.json` 保留对外文档）。

## git commit

- 主实现提交：`95df48ff3e0d9293da17e4891280245532d14955`（`feat: rxcheck Go 1.22 + Gin 完整实现并验证`）
- 最终提交（回填本报告 commit hash）：见 `git log -1 --format=%H`

## 偏离说明

- MinIO 控制台端口未映射到宿主机（47021 已被其他项目占用），仅 MinIO API 端口 47020 对外；控制台在容器网络内 9001 可用。
- 提示词技术表含「异步队列 asynq / Redis Stream」，实现选用 Redis Stream（避免额外依赖 asynq 及其 worker 部署复杂度）。
- 医生强制通过仅允许「警告」类处方（提示词原文为警告类），拒绝/强制通过后的终态不可再审核。
