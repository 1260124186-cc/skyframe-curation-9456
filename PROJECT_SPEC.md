# SkyFrame Curation 项目规格

## 项目目标
SkyFrame Curation 为天文影像研究团队协调一次观测会话中的曝光帧登记、质量分析、人工复核和研究发布。服务把原始帧元数据转化为可追踪的候选集和公开摘要，避免研究人员在不同阶段使用不一致的质量标准。

## 用户角色
- 观测员：创建观测会话并登记望远镜曝光帧。
- 研究协调员：触发会话分析并跟踪候选帧数量。
- 复核员：确认高质量候选帧是否适合进入发布集。
- 研究读者：读取已发布会话的可复现摘要。

## 核心实体
- Session：具有目标、观测窗口、状态和版本的影像观测会话。
- Capture：归属会话的曝光帧，包含滤镜、曝光时长、天空稳定度和校验摘要。
- Analysis：对一批曝光帧执行的质量分析，保存候选数量和平均分。
- Candidate：由分析生成、等待复核的高质量帧线索。
- Review：复核员对候选集给出的确认或退回意见。
- Release：已发布的研究影像集摘要，记录版本和可读结论。

## 业务流程
### 创建观测会话
观测员通过 `POST /v1/sessions` 提交研究目标、观测窗口和仪器名称。服务校验字段、生成唯一会话并进入 `collecting` 状态。

### 登记曝光帧
观测员通过 `POST /v1/sessions/{id}/captures` 提交帧名称、滤镜、曝光时长、天空稳定度和星点数量。服务要求会话处于 `collecting` 状态，生成校验摘要并累计帧统计。

### 运行质量分析
研究协调员通过 `POST /v1/sessions/{id}/analyze` 启动分析。服务要求至少两帧输入，按质量规则计算候选帧、聚合分析结论，并将会话转入 `reviewing` 状态。

### 复核候选帧
复核员通过 `POST /v1/sessions/{id}/review` 提交确认结论和说明。确认后会话转入 `ready`，退回后恢复 `collecting` 以便补充曝光帧。

### 发布研究影像集
研究协调员通过 `POST /v1/sessions/{id}/publish` 发布已确认的候选集。服务构建版本化摘要，将会话标记为 `published`，研究读者可通过 `GET /v1/sessions/{id}/summary` 查询。

## 状态与规则
Session 的正常状态序列为 `collecting`、`analyzing`、`reviewing`、`ready` 和 `published`。只有 collecting 可登记曝光帧；analyzing 必须有至少两帧；reviewing 只能复核当前分析版本；ready 才能发布。每帧曝光时长必须为正，天空稳定度必须在 0 到 1 之间，候选帧必须满足质量分阈值。发布摘要必须绑定已经确认的复核意见。

## 接口与验证
- `GET /healthz` 返回服务状态。
- `POST /v1/sessions` 创建观测会话。
- `POST /v1/sessions/{id}/captures` 登记曝光帧。
- `POST /v1/sessions/{id}/analyze` 启动质量分析。
- `POST /v1/sessions/{id}/review` 确认或退回候选集。
- `POST /v1/sessions/{id}/publish` 发布影像集。
- `GET /v1/sessions/{id}/summary` 读取发布摘要。
- 五个 `/v1/demo/*` 入口会走真实服务路径，分别验证登记、分析、复核、发布和摘要读取。
