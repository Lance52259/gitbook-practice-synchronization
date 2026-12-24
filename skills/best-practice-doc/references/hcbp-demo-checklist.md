# hcbp-demo 变更清单速查（中英双语）

本清单是 [`SKILL.md`](../SKILL.md) 的速查摘要，生成时以 Skill 正文为准。若与 C 仓（`$C_REPO`，如 [chnsz/hcbp-demo](https://github.com/chnsz/hcbp-demo)）旧模板或风格规则冲突，仍按本 Skill 执行。

对照文件：

- Skill：[`skills/best-practice-doc/SKILL.md`](../SKILL.md)
- 正文模板：[`templates/best_practice_template.md`](../../../templates/best_practice_template.md)、[`templates/best_practice_template_en.md`](../../../templates/best_practice_template_en.md)
- 分类页模板：[`templates/category_index_template.md`](../../../templates/category_index_template.md)、[`templates/category_index_template_en.md`](../../../templates/category_index_template_en.md)

## 强制顺序（1 → 8）

英文侧（2–5）先按**英文实践标题（H1）字母序**定目录；中文侧（6–8）**跟随**英文路径顺序。不要按 `{practice}.md` 文件名排序。

| # | 文件 | 动作 |
|---|------|------|
| 1 | `docs/zh-cn/best-practices/{service}/{practice}.md` | create |
| 2 | `docs/en-us/best-practices/{service}/{practice}.md` | create |
| 3 | `docs/en-us/best-practices/{service}/index.md` | create（新服务：**Anti-DDoS 同等篇幅**）或 update 列表项（含说明） |
| 4 | `docs/en-us/best-practices/README.md` | update 文档导航（**新服务必做**；简介从 index `## What is` 首段截取） |
| 5 | `docs/en-us/SUMMARY.md` | update：插入实践行；**新服务**再插入服务块 |
| 6 | `docs/zh-cn/best-practices/{service}/index.md` | create（新服务：同等规范）或 update（顺序对齐英文 index） |
| 7 | `docs/zh-cn/best-practices/README.md` | update（简介从 index `## 什么是` 首段截取；顺序对齐英文 README；新服务必做） |
| 8 | `docs/zh-cn/SUMMARY.md` | update（对齐英文 SUMMARY；新服务含服务块） |

## 红线

- 中英 `SUMMARY.md` 一定存在，只定点插入，禁止整文件重写
- 中英 `SUMMARY.md` 中各服务的目录名称必须严格按照华为云官方约定的服务称谓进行书写，如 `GaussDB` 不能写成 `GAUSSDB`, `GeminiDB` 不能写成 `GEMINIDB`
- 禁止只生成中文、省略英文（必须同时生成两种语言）
- 禁止根据中文导航的章节或目录顺序确认英文导航的顺序(禁止先改中文导航再改英文导航)
- 英文源码参考链接锚文本：`Best Practice Source Code Reference For {ServiceName} {PracticeObject}`（如 `… For AAD Black/White Lists`；**不要**带 `Deploy`；勿颠倒语序）
- 中文源码参考链接锚文本：`{服务名}{场景}最佳实践源码参考`（「最佳实践」字样只出现在源码锚文本，不出现在正文 H1）
- 正文 H1 / index 列表：中文 `部署…`、英文 `Deploy …`；禁止 `AAD黑白名单最佳实践` / `AAD Black/White Lists`，且H1禁止重复出现服务名称（冗余表述）
- 准备工作链接：服务级实践用 `../../introductions/prepare_before_deploy.md`；嵌套实践（如 `dms/kafka/`、`workspace/desktop/`）用 `../../../introductions/prepare_before_deploy.md`
- 嵌套实践的 index 链接保留中间目录，如 `kafka/instance_configuration.md`
- 新建英文分类页列表标题必须是 `## Best Practices List`，禁止 `## Best Practice List`；已有 `###` 分组时保留分组
- H1/场景须对齐本实践 HCL；`eip-with-shared-bandwidth` ≠ associate（资源内 WHOLE+id vs `eip_bandwidth_associate`）
- 资源章节 H2 固定为 `## 相关资源/数据源` / `## Related Resources/Data Sources`，禁止改成 `## 相关资源`、`## 相关数据源`、`## Related Resources`、`## Related Data Sources` 或 `## Related Resources and Data Sources`
- 导语和子标题只写实际存在的部分：同时有资源和数据源时写「资源和数据源」/ `resources and data sources`；只有资源时写「主要资源」/ `main resources` 并省略空 `### 数据源`；只有数据源时写「主要数据源」/ `main data sources` 并省略空 `### 资源`。生成时不要照抄现网 DEH 英文导语里的单数 `main data source`
- 数据源显示名必须带 `data.` 前缀，如 `data.huaweicloud_availability_zones`；不要照抄现网 DEH 缺少该前缀的写法
- 无 region 参数时，每一处英文注释都必须使用 Skill 固定句 `inherits the region specified in the current provider block`，不要照抄现网 `defaults to` / `defaults to inheriting` / `inherits the region from`，也不要在同一文档混用新旧句式
- 源码锚文本必须含服务名：中文 `{服务名}{场景}最佳实践源码参考`，英文 `Best Practice Source Code Reference For {ServiceName} {PracticeObject}`；嵌套 DMS 实践须含 `DMS`；不要照抄现网 DEH / Kafka 缺服务名的锚文本
- tfvars 步骤标题含「（可选）」/ `Required … (Optional)`
- 步骤 HCL 内联 `variable`；无 region 参数时用完整 region 缺省继承注释
- 同一 `variable "name"` 全文仅声明一次；后续步骤禁止重复粘贴（生成后自检去重）
- 中英 `best-practices/README.md` 新服务简介须从 index「什么是 / What is」首段截取，禁止 Terraform 占位句
- 新建 `index.md`：What is ≥2 段；Overview/简述必须两段固定套话；List 含导语 + `* [与 H1 一致的标题](file.md) - 说明`；参考资料第二条为 Terraform 官方文档（非 Provider）
- 禁止精简版 `index.md`：产品介绍只写一段、Overview/简述只写一句且不用固定套话、列表没有导语或只有不带说明的裸链接、参考资料第二条写成 Provider 文档

## 示例对照

- 中文正文：`docs/zh-cn/best-practices/ecs/simple_instance.md`
- 英文正文：`docs/en-us/best-practices/ecs/simple_instance.md`
- 分类页（权威）：`docs/{zh-cn|en-us}/best-practices/anti-ddos/index.md`
- 源脚本根：由 `$B_REPO` + `$B_DEFAULT_BRANCH` + `$B_EXAMPLES_PATH` 决定（如 https://github.com/huaweicloud/terraform-provider-huaweicloud/tree/master/examples）
