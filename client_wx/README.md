# 王者荣耀AI策略助手 · 微信小程序

F · Issue #6 ｜ 只验证首页跳转和离线请求。G 在同一个工程里继续 #7，并在 #20 对齐正式样例和完成独立离线复测。

## 导入和验证

1. 微信开发者工具选择「小程序 → 导入」，选仓库内含 project.config.json 的 client_wx 目录。使用测试号，touristappid 仅作占位。勿提交个人配置或凭据。
2. 点击编译。无需安装 npm 包、构建 npm 或启动 Go。首页只有「打开聊天占位页」按钮。
3. 点击按钮，预期显示来源 home；第一轮显示 s001、a001、k001，第二轮显示 s001、a002。第二轮的建议、风险和引用为空数组，对应区域应隐藏；第一轮的引用仍保留。左上角返回应回到首页。
4. 按下文切到 error 并重新编译，进入占位页应显示失败提示和重试按钮。恢复 answer 后再编译。记录工具版本、系统、截图和实际结果，交给 F 复核。

选用微信原生 JavaScript、WXML、WXSS 和内置组件，避免额外构建步骤。公共组件按需用原生 Component。导入无需 Node.js。维护脚本已在 Node.js 22.23.5 和 24.24.0 下通过测试。

## F 自测记录（2026-12-18）

Ubuntu 24.04 x86_64，微信开发者工具 Linux 社区版 2.02.2612010 Stable，基础库 3.18.2。模拟器首页可打开聊天示例，来源 home，三个 ID 依次为 s001、a001、k001。使用本地样例，未连接真实后端。失败和重试仅通过脚本验证，待 G 独立导入复测。

控制台显示 Electron 安全警告（关闭 webSecurity、允许不安全内容、内容安全策略不足），另有两条工具资源预加载提示及一条热重载提示。测试仅使用可信本地样例，避免在该环境中加载陌生内容或使用生产凭据。

## G 复测记录（2026-12-23）

Windows，微信开发者工具 2.02.2612222 Nightly。未启动后端，使用 `mock/` 中的本地样例。

- 正常两轮：来源为 home，第一轮显示 s001、a001、k001，第二轮显示 s001、a002；第二轮空区域隐藏，第一轮回答和引用保留。截图：`验收1-正常两轮.png`。
- 首问失败：显示“请求失败，请重试”和重试按钮，不显示回答。截图：`验收2-首问失败.png`。
- 首问失败后恢复：完整两轮恢复，失败提示和重试按钮消失。截图：`验收3-首问失败后恢复.png`。
- 追问失败：显示失败提示和重试按钮，第一轮 s001、a001、k001 及回答、引用保留，不显示第二轮。截图：`验收4-追问失败.png`。
- 追问失败后恢复：完整两轮恢复，失败提示和重试按钮消失。截图：`验收5-追问失败后恢复.png`。

复测后已恢复 `answer` 和 `follow-up` 的正常样例配置。以上截图作为 Issue #20 PR 附件提交，不纳入项目源码目录。

## G 如何接入

以下路径相对 miniprogram/。pages/home/ 由 F 维护，pages/chat/ 是给 G 的最小示例，G 直接扩展此页。components/ 放共享组件，services/ 放请求，mock/ 放样例。F 维护 app.json、公共组件、路由和请求层。公共文件变更先在 #6/#7 说明路径、参数和调用方，由 F 整合，避免两套入口。

新增页面例如 pages/history/index，建立 index.js、index.wxml，按需添加 index.json、index.wxss。由 F 将 pages/history/index 追加到 app.json 的 pages 数组，首页保留首位。目录用小写短横线，组件如 components/empty-state/index，方法用小驼峰。编辑器统一 UTF-8、LF、两空格缩进，JS 单引号、无尾分号，JSON 双引号无注释。提交前运行 git diff --cached --check。

首页用 wx.navigateTo 打开 /pages/chat/index?from=home，聊天页在 onLoad(options) 读取 options.from。业务跳转只传约定的字符串 ID，动态值用 encodeURIComponent 编码，在目标页解码一次。不要传正文或凭据。

两层目录下的页面可在 async 方法中这样调用，完整的加载、异常和重试见 pages/chat/index.js。

```js
const { request } = require('../../services/request')
const data = await request('answer')
this.setData({ result: data })
```

## 数据与测试

遵循后端的 [HTTP 公共接口约定](../docs/api/README.md)。聊天占位页分别调用 `request('answer')` 和 `request('follow-up')`，由 `services/request.js` 统一解析本地样例。

- 成功响应 `{ trace_id, data }` 只向页面返回 `data`。
- 失败响应 `{ trace_id, error: { code, message } }` 抛出 Error，保留字符串错误码、消息和请求编号。
- 请求编号为空、缺少有效数据和错误、两者同时存在或错误字段无效时，报告“响应格式错误”。

离线复测时，在 `services/request.js` 将 `scenario` 中的 `answer: 'answer'` 改成 `answer: 'error'`，重新编译后进入聊天页，检查“请求失败，请重试”和重试按钮。恢复原值并重新编译后再次进入，确认显示两轮 ID。将 `follow-up: 'follow-up'` 临时改为 `follow-up: 'error'` 时，首轮回答应保留并显示失败提示；复测后恢复原值。未来接入网络时只替换请求层的 `readLocal` 调用。

`mock/answer.json` 和 `mock/follow-up.json` 应分别与 `docs/api/examples/agent-first-question.json`、`agent-follow-up.json` 完全一致，`mock/error.json` 是 F 的失败样例。C、D 的正式源样例已在 `docs/api/examples/` 维护；D 已确认 `k001` 为统一的小写联调测试知识 ID，标题为“测试用：李白英雄玩法”，知识实体使用 `game_versions=["TEST_VERSION"]`，Agent 引用使用单数 `game_version="TEST_VERSION"` 和 `revision=1`。G 新增的 `follow-up.json`、独立请求名和 `scripts/sync.js` 变更已在 PR #15 中由 F 复核；Issue #20 的样例同步和 README 更新仍需在 PR 中请 F 复核。页面不得直接引用样例。`samples.js` 是随工程提供的 JS 数据模块，保证首次导入不需要构建；只改源 JSON，再在 `client_wx` 下执行以下命令。

```sh
node scripts/sync.js
node scripts/sync.js --check
node scripts/test.js
```

后两条可直接复测。脚本用替身模拟 Page 和 wx，检查两轮 ID、引用、空数组、失败、重试、样例替换、无效响应及页面无固定样例 ID，但不验证微信界面。若更新样例，连同 `samples.js` 一起提交。

## 页面跳转与状态约定

以下由 G 汇总至 docs/design/02-小程序页面与接口.md，知识 ID 和页面参数已在 #4、#7 及 PR #15 中确认。本期仅实现首页到聊天示例，详情页尚未注册或实现。

| 路径或状态 | 预期行为 |
| --- | --- |
| 首页 → 搜索 → 详情 | 搜索结果携带 knowledge_id，详情按该 ID 查询 |
| 首页 → 聊天 → 引用 → 详情 → 返回聊天 | 详情约定路径为 /pages/detail/index，只传被点击项的 knowledge_id；使用 navigateTo 保留聊天页，navigateBack 返回，保留会话和滚动位置 |
| 首页 → 备战、个人中心 | 预留一级入口，后续补齐 |
| 搜索成功但列表为空 | 保留关键词，显示“没有找到相关内容，换个关键词试试” |
| 详情不存在或已下线 | 显示“内容不存在或已下线”，允许返回上一页 |
| 请求失败 | 保留输入，提示“请求失败，请重试”，允许重试，避免重复请求 |
