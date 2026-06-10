# 食品标签版本运营协同系统

## 项目概述

食品标签版本运营协同系统是一个面向食品行业的标签版本管理平台，主要服务于法规资料专员、包装设计师和品控经理。系统覆盖比对标签版本、冻结生效版本、追踪旧版替换和异常闭环的完整业务链路。

## 核心数据实体 (9个)

| 实体 | 说明 | 核心字段 |
|------|------|---------|
| LabelVersion | 标签版本 | 编号、名称、状态、负责人、标签版次 |
| IngredientDeclaration | 配料声明 | 编号、名称、状态、负责人、配料声明 |
| NutritionFact | 营养成分表 | 编号、名称、状态、负责人、营养成分 |
| PackageSpec | 包装规格 | 编号、名称、状态、负责人、包材编码 |
| ReviewOpinion | 审核意见 | 编号、名称、状态、负责人、生效批次 |
| ApplicableProduct | 适用产品 | 编号、名称、状态、负责人、标签版次 |
| EffectiveDate | 生效日期 | 编号、名称、状态、负责人、配料声明 |
| ProcessingRecord | 处理记录 | 编号、名称、状态、负责人、营养成分 |
| ExceptionEvent | 异常事件 | 编号、名称、状态、负责人、包材编码 |

## 核心页面 (8个)

1. **业务驾驶舱** - 版本替换及时率、审核退回率、适用产品覆盖率、待处理事项
2. **比对标签版本创建页** - 分步表单录入标签版本、配料声明、营养成分表
3. **收集审核意见协作看板** - 按阶段、责任人和异常类型拖拽流转
4. **冻结生效版本复核页** - 调用后端计算 API 输出风险分和解释
5. **异常中心** - 旧版误用与配料声明不一致，支持分派、备注、关闭和复盘
6. **审核意见追溯时间线** - 展示关键事件、附件摘要和状态变化
7. **配置页** - 维护阈值、评分权重、状态机和 seed 数据
8. **报表页** - 导出 CSV/JSON，展示趋势、排名和闭环率

## 领域业务规则 (5条)

1. **旧版误用处理规则**: 旧版误用持续超过配置阈值时，系统必须生成高优先级异常，禁止直接归档
2. **版本替换及时率计算**: 根据标签版本状态、配料声明完整性、比对标签版本准时情况和异常次数加权计算
3. **审核意见关闭前置条件**: 完成前不能进入最终关闭状态，若存在配料声明不一致必须先生成复核任务
4. **营养成分表资源冲突检测**: 同一营养成分表在同一时间窗口内不能重复占用关键资源，冲突时给出替代建议
5. **审核退回率溯源**: 统计页必须能解释审核退回率变化来源，拆分为正常、异常、超时和人工调整四类

## 后端 API (12+ endpoints)

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/label-versions | 标签版本列表 |
| POST | /api/v1/label-versions | 创建标签版本 |
| GET | /api/v1/label-versions/:id | 获取标签版本详情 |
| PUT | /api/v1/label-versions/:id | 更新标签版本 |
| PUT | /api/v1/label-versions/:id/status | 状态流转 |
| DELETE | /api/v1/label-versions/:id | 删除标签版本 |
| GET | /api/v1/review-opinions | 审核意见列表 |
| POST | /api/v1/review-opinions | 创建审核意见 |
| PUT | /api/v1/review-opinions/:id/status | 更新审核意见状态 |
| GET | /api/v1/exception-events | 异常事件列表 |
| POST | /api/v1/exception-events | 创建异常事件 |
| PUT | /api/v1/exception-events/:id/assign | 分派异常 |
| PUT | /api/v1/exception-events/:id/close | 关闭异常 |
| POST | /api/v1/risk/calculate | 计算风险分 |
| GET | /api/v1/statistics/dashboard | 仪表盘统计 |
| GET | /api/v1/statistics/rejection-rate | 退回率分析 |
| GET | /api/v1/statistics/timeline/:type/:id | 追溯时间线 |
| GET | /api/v1/statistics/report | 报表数据 |
| GET | /api/v1/configs | 配置列表 |
| POST | /api/v1/configs | 更新配置 |

## 安装与启动

### 前置条件

- Node.js >= 18
- Go >= 1.22
- PostgreSQL 16

### 1. 启动数据库

### 2. 初始化后端

```bash
cd backend
go mod tidy
go run src/main.go
```

后端服务将在 http://localhost:8080 启动，自动执行数据库迁移和种子数据初始化。

### 3. 初始化前端

```bash
cd frontend
npm install
npm run dev
```

前端服务将在 http://localhost:5173 启动，自动代理 API 请求到后端。

## API 测试

### 使用 curl 测试

```bash
# 获取仪表盘统计
curl http://localhost:8080/api/v1/statistics/dashboard

# 获取标签版本列表
curl http://localhost:8080/api/v1/label-versions

# 创建标签版本
curl -X POST http://localhost:8080/api/v1/label-versions \
  -H "Content-Type: application/json" \
  -d '{"code":"LV-TEST-001","name":"测试标签","owner":"测试人员","label_revision":"V1.0"}'

# 计算风险分
curl -X POST http://localhost:8080/api/v1/risk/calculate \
  -H "Content-Type: application/json" \
  -d '{"label_version_id":1}'

# 获取异常事件列表
curl http://localhost:8080/api/v1/exception-events

# 重置种子数据
curl -X POST http://localhost:8080/api/v1/seed
```

## 运行测试

### 后端测试

```bash
cd backend
go test ./tests/...
```

### 前端测试

```bash
cd frontend
npm test
```

## Seed 数据说明

- **正常数据**: 已生效的标签版本、审核通过的意见
- **异常数据**: 配料声明不一致、旧版误用
- **超时数据**: 审核超时、生效日期冲突
- **历史数据**: 已替换、已归档的版本
- **计算数据**: 用于风险评分计算
- **统计数据**: 用于仪表盘展示

## 技术栈

### 后端
- **语言**: Go 1.22
- **框架**: Gin
- **ORM**: GORM
- **数据库**: PostgreSQL 16

### 前端
- **框架**: React 18
- **语言**: TypeScript
- **构建**: Vite
- **UI**: Mantine 7
- **图表**: Recharts
- **状态**: Zustand
- **路由**: React Router 6
- **HTTP**: Axios

## 领域术语

| 术语 | 说明 |
|------|------|
| 标签版次 | 标签版本的迭代编号，如 V2.1 |
| 配料声明 | 食品配料的具体声明内容 |
| 营养成分 | 能量、蛋白质、脂肪、碳水化合物、钠等 |
| 包材编码 | 包装材料的唯一编码，如 MAT-TB-250 |
| 生效批次 | 标签版本生效的产品批次，如 B2025-001 |
| 风险雷达 | 可视化展示风险评分的雷达图 |
| 评分矩阵 | 展示风险评分因子的详细权重计算表 |

- [x] 前端能创建业务记录
- [x] 调用后端计算 API
- [x] 展示规则解释
- [x] 处理异常（分派、备注、关闭）
- [x] 查看追溯链
- [x] 导出报表（CSV/JSON）
- [x] 前端 >= 24 个代码文件
- [x] 后端 >= 24 个代码文件
