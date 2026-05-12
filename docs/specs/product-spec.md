# Strong App Product Spec

## 1. Summary
- Problem statement:
  当前 `strong-app` 需要从空目录演进为可部署的多用户训练记录系统，替代 `strong-lite` 的单机本地实现。
- Business goal:
  交付一个前后端分离的 Web 版本，支持用户注册登录、模板管理、动作库、进行中训练和历史记录。
- Success metrics:
  - 用户可独立注册并隔离访问自己的数据。
  - 模板、训练、历史主流程可从浏览器端完整跑通。
  - 后端 API 契约稳定，前端可独立联调。

## 2. Requirements
- Functional requirements:
  - 邮箱密码注册、登录、获取当前用户。
  - 动作库：创建、列表、按需包含已归档项、归档保护。
  - 模板：列表、创建、详情、更新、删除。
  - 训练：获取 active workout、从模板启动、更新组数据、完成训练、查询历史、查询详情。
  - 所有业务数据必须按 `user_id` 隔离。
- Non-functional requirements:
  - 后端采用 Go + Postgres + REST。
  - API 错误返回统一为 `{ "error": "message" }`。
  - JWT Bearer Token 鉴权。
  - 关键业务规则在服务层和数据库约束两处共同保障。
- Out of scope:
  - OAuth 登录。
  - 多租户组织模型。
  - 移动端原生适配。

## 3. Contracts
- Auth:
  - `POST /api/auth/register`
  - `POST /api/auth/login`
  - `GET /api/me`
- Exercises:
  - `GET /api/exercises`
  - `POST /api/exercises`
  - `POST /api/exercises/{id}/archive`
- Templates:
  - `GET /api/templates`
  - `POST /api/templates`
  - `GET /api/templates/{id}`
  - `PUT /api/templates/{id}`
  - `DELETE /api/templates/{id}`
- Workouts:
  - `GET /api/workouts/active`
  - `POST /api/workouts/start`
  - `PATCH /api/workout-sets/{id}`
  - `POST /api/workouts/{id}/complete`
  - `GET /api/workouts/history`
  - `GET /api/workouts/{id}`
- Invariants:
  - 模板名对同一用户唯一。
  - 动作名对同一用户大小写不敏感唯一。
  - 模板至少一个动作，每个动作至少一组。
  - reps 必须为整数，weight 必须为有限数字。
  - 每个用户最多一个 active workout。

## 4. Implementation Plan
- Milestones:
  - 完成 backend spec 与执行计划。
  - Backend Phase 1: 完成可启动 API 基础设施、Postgres 迁移、健康检查、注册、登录、`/api/me`。
  - Backend Phase 2: 完成动作库、模板、训练和历史 API。
  - 完成前端联调与浏览器验收。
- Dependency order:
  - schema -> repository -> service -> auth middleware -> handlers -> integration tests -> frontend wiring

## 5. Test Plan
- Happy path:
  - register -> login -> create template -> start workout -> complete workout -> history visible
- Edge/failure cases:
  - duplicate email/template/exercise
  - unauthorized access
  - cross-user access
  - active workout idempotency
  - archive blocked by template/history references
- Regression coverage:
  - response shape stability for template/workout detail
  - deterministic `completed_at`

## 6. Risks and Assumptions
- Risks:
  - 当前仓库还没有统一的 shared contract package，前后端类型可能漂移。
  - 从空目录直接实现，容易把 scaffolding 和 production logic 混在一起。
- Mitigations:
  - 先固化 spec，再按后端计划推进。
  - 以数据库约束 + integration tests 锁住关键行为。
- Explicit assumptions:
  - 第一阶段只做单实例部署。
  - JWT secret 通过环境变量配置。

## 7. Rollout and Validation
- Rollout strategy:
  - 先本地 docker compose + Go API 验证，再做前端联调。
- Monitoring checks:
  - auth 401/409 比例
  - 5xx 错误日志
  - workout start/complete 成功率
- Rollback conditions:
  - 关键主链路无法完成或跨用户数据隔离失效
