# FieldGo

FieldGo 是一个本地运行的**表格批处理工具集**。它把一次表格处理组织成一个**项目**：选择一批源表，确定合并方式，应用一套可复用规则，预览结果并导出；每次导出都会留下可追溯的运行记录。

当前版本内置两个工具：**表格转换**（导入 Excel、CSV 或 JSONL 源表，按「源表字段 → 转换规则 → 新表字段」生成新表）与 **stand_query 生成**（逐行调用兼容 OpenAI 的 LLM 生成并校验 `stand_query`）。界面使用 [MyGo](https://mygo.run) 的原生 UI（GPU 绘制），**没有 webview，也没有前端构建**，单个 Go 可执行文件即可运行，数据不上传。

在线使用文档（含界面截图与操作说明）：<https://yf2ljykclb.xfchat.iflytek.com/docx/doxrz5SawHwmJeNWHITylr8hI2P>。应用内可通过「帮助 → 使用文档」或「关于 FieldGo → 使用文档」打开。

## 设计原则

- **本地优先**：源表不复制进应用数据目录，运行时按路径重新读取；规则、项目和运行记录都是可读 JSON。
- **项目化**：源表列表、合并方式和规则集引用保存在项目里，重启后恢复同一个工作上下文。
- **规则可复用**：规则集是独立的版本化文档，可导入、导出、重命名，并在列名兼容的另一张表上直接套用。
- **可审计**：每次导出写入运行记录，包含输入、输出、行数和校验问题数。
- **面向工具集**：工具共享同一套项目、规则库和运行记录；新增工具只需增加自己的执行器和视图，而不是重建存储层。

## 当前工具：表格转换

### 输入与输出

- 输入：`.xlsx` / `.xlsm` / `.xltx` / `.xls` / `.csv` / `.tsv` / `.txt` / `.jsonl` / `.ndjson` / `.json`
- 输出：`.xlsx`、`.csv` / `.tsv`、`.jsonl` / `.json`
- CSV 自动识别逗号、制表符、分号和竖线；自动处理 UTF-8 BOM、UTF-16 与 GB18030。
- 导出 CSV 带 UTF-8 BOM，Excel 直接打开中文不乱码。

### 多源表合并

打开时可多选文件：

- 字段集合相同的源表**追加行**，保留第一张表的列顺序。
- 结构不同时可确认后**按行号横向合并**；第二张起的字段名带文件名前缀。这是按行号拼接，不是主键关联。
- 混合结构的项目在下次启动时会直接恢复，不重复弹确认。

### 12 种转换

| 转换 | 说明 |
| --- | --- |
| 原样输出 | 直接复制源字段 |
| 固定值 | 常量列 |
| 值映射 | 旧值 → 新值，表格行或整段文本两种编辑方式 |
| 拆分字段 | 按分隔符取第 N 段（分隔符支持 `\n`、`\t`） |
| 多列拼接 | 多个字段按顺序与连接符拼接（连接符支持 `\n` 换行、`\t` 制表符） |
| 模板拼接 | `{字段}` 占位符模板 |
| 条件比较 | `{a}:{b} == {c}` 等表达式，输出 是/否、True/False、1/0、真/假 |
| JSON 对象 | 多个字段按顺序组合为 JSON 对象 |
| 去首尾空白 | 去掉首尾空白 |
| 压缩空白 | 连续空白折叠为一个，保留首尾 |
| 大小写转换 | 大写 / 小写 |
| 日期格式化 | 支持 `YYYY-MM-DD`、`YYYY/MM/DD`、`YYYY年MM月DD日` 等模式 |
| JSON 对象 | 选择多个源字段组合为 JSON，按选择/拖动顺序输出；可改输出 key，支持文本模式整段粘贴 |

**不做输出类型强转**：规则处理后的文本直接输出；日期、数值等转换只改变文本形式。

### 编辑与预览

- 中间区域分为「源表字段 / 转换规则 / 新表字段」三列，每张规则卡片生成一个新表字段。
- 转换规则栏可翻转为规则图谱，显示源字段与新表字段之间的引用连线。
- 规则卡片左侧手柄可拖动排序，输出列顺序随规则顺序变化。
- JSON 组合列按选择顺序输出；已选字段行可拖动调整顺序，表格模式与文本模式保持同步。
- 字段列表显示每个来源列被多少条输出列引用；点击字段会高亮相关输出列。
- `新增列` 创建一个无来源、空值的输出列。
- 源表字段右键可直接以此字段新建输出列；新表字段右键可在其上方/下方插入新列。
- 预览只转换前 100 行并统计问题数；导出时才遍历全部行。
- 源表和新表位于同一个横向滚动面上，顶部 tab 是块形拖动滑块；三列规则区可以在两侧收起，让当前表占满窗口。
- 缩放 50%–200%，支持跟随系统 / 浅色 / 深色外观。

### 规则库与预设

- 内置「全链路表格转换」预设，随应用提供，不会被编辑覆盖。
- 每个工具有自己的规则库：表格转换工具保存在 `tools/table-convert/rules/`；编辑后自动保存，支持立即保存、另存为、重命名、删除、导出和导入。
- 导入的规则会复制进规则库并立即选中，与自建规则完全同等。
- 打开新表时，若当前规则能覆盖全部来源字段则自动套用，否则使用“每个字段原样复制”的默认规则。
- 仓库的 `examples/全链路表格转换.json` 与内置预设内容一致，便于查看和外部复用。

## 当前工具：stand_query 生成

工具 ID 为 `stand-query`，标题「stand_query 生成」。它读取一张含 `uid`、`text`、`service`、`intent`（可选 `type`、`lang`）列的表格，按 `uid` 把同一会话的多行 `text` 依次拼接成多轮上下文，逐行生成训练数据字段 `stand_query`，做确定性校验并在失败时自动把错误回灌模型修复（最多 2 轮）。

- 支持 `xlsx / xlsm / xls / csv / tsv / jsonl / json` 输入；列名自动匹配，也可在界面手动映射（每个映射框上方有可见字段标签）。
- 上下文规则：同一非空 `uid` 的多行按表格行序视为一轮对话，第 i 行的上下文 = 该 `uid` 前面各行 `text`（作为历史轮）+ 本行 `text`（最后一轮）；`uid` 为空的行各自作为独立单轮；`text` 为空的行报错。`type` / `lang` 可留空（`lang` 留空用全局默认）。上下文按实际训练链路格式渲染为多行文本：`用户:<text>`，每个非末轮后跟一行空 `系统:`（冒号为英文半角，末轮不带 system）；同一份文本用于界面预览/悬浮提示、缓存键、槽值出现校验和送模型上下文。
- 语种支持 AutoEval 平台全语种列表（与 `AutoEval/app/locales.py` 的 `LOCALES` 一致）：`en-US / ru-RU / ar-SA / th-TH / ja-JP / ms-MY / id-ID / de-DE / fr-FR / es-ES / pt-PT / it-IT / pl-PL / da-DK / nl-NL / nb-NO / sv-SE / sl-SI / zh-CN`；`lang` 列和全局默认接受完整代码、短代码（如 `de`/`da`/`en`/`ja`）、中文语种名或英文名，统一归一为完整代码；行内未知语种会报错而不是静默回退。
- 协议唯一来源是 `intent_protocol.json`（内嵌快照来自 `Multilingual_Data_Process/common/data/protocol/intent_protocol.json`），不读取其他分散协议文件；只接受 active 意图。工具设置中提供「导入协议…」「导出协议…」「恢复内置协议」，也支持填写外部协议路径。导入前做结构校验，非法文件不会覆盖当前生效协议；合法文件保存到 `tools/stand-query/protocol.json` 并立即生效，重启后仍生效。界面展示当前协议来源（内置快照/已导入/外部路径）、schema 版本与内容 hash。
- 所有行为从当前加载的协议数据现算，不硬编码 service/intent 特例：`stand_query` 是否必填/置空读协议布尔值；单一无占位常量模板（如固定页面话术）直接输出模板正文；槽位形态（allowed_slots 的 indexed/扣槽/抽槽、成对尾部槽）均按协议声明通用处理。
- 工具设置页配置 Base URL、模型、API Key（界面掩码）、并发数（1–16）、超时、默认语言（AutoEval 全语种 19 项，默认 `de-DE`）、协议路径与「允许槽值不在原文（忽略实体检查）」。配置保存在 `tools/stand-query/config.json`，API Key 只写入本机应用数据目录。
- 批量开始前弹确认框，展示总行数、跳过/不调用模型行数、缓存命中、预计调用模型次数、模型与并发数。
- 确定性校验覆盖：service/intent/type/lang 合法性（行内未知语种报错）、stand_query 必填/置空、`【】`/协议式占位/`#`/`%`、占位符与 `&&` 映射一一对应与顺序、allowed_slots、扣槽/抽槽、indexed 连续编号、成对尾部槽（如 dateOrig/endDateOrig）、固定话术、中文骨架、协议模板/枚举/槽值内的拉丁缩写与专名白名单、槽值外禁非 ASCII 拉丁变音字母词及其他语种脚本字符（俄语/阿拉伯语/泰语/日语假名/韩语等）、槽值非空/小写/在拼接后的上下文原文中出现。
- 生成结果按协议内容 hash、模型、输入内容等计算缓存键保存到 `tools/stand-query/cache.jsonl`，同表重跑不重复调用模型；导入/修改协议后 hash 变化，旧缓存自动不命中；「重新生成」会清空缓存。
- 映射完成后下方立即实时预览每行输入上下文（canonical 多行格式）、`uid` / `text` / `service` / `intent` / `type` / `lang` 映射值和结果列占位，无需先点「开始生成」；必需映射缺失时给出明确提示。生成中和生成完成时按行更新单元格，不重建表格、不重置滚动位置；输入上下文单元格保留换行并以多行悬浮提示显示完整内容。
- 结果表预览 + 导出 `.xlsx / .csv / .tsv / .jsonl / .json`：输出 `stand_query`、`type`、`status`、`issues` 四列——若原表已有同名列（例如输入已含 `type` 或 `stand_query`）则原地覆盖，不产生重复表头；缺少的列追加在原始列顺序末尾。生成完成与导出都会写入 `tools/stand-query/runs/` 运行记录。
- 关闭应用后重新打开会恢复上次使用的工具（`app.json` 的 `tool` 字段），stand_query 页面同时恢复上次的输入表和工具配置。
- 输出状态：`ok`、`repaired`（经过回灌修复）、`skipped`（短路跳过）、`failed`（保留最后候选并写明全部 issues）。

## 批处理模型

FieldGo 的持久化数据围绕三个概念组织：

| 概念 | 含义 | 存储位置 |
| --- | --- | --- |
| 工作区 | 当前项目、页签和示例状态 | `tools/<tool>/workspace.json` |
| 项目 | 一批源表 + 合并方式 + 规则集引用 | `tools/<tool>/projects/<id>.json` |
| 运行记录 | 一次导出的输入、输出和校验结果 | `tools/<tool>/runs/<id>.json` |

每个工具使用独立目录；表格转换工具的 ID 是 `table-convert`，默认项目在 `tools/table-convert/projects/default.json`。全局外观、窗口设置与上次使用的工具保存在根目录的 `app.json`；后续新增的工具复用同一套工具目录结构。

一次运行产出一个合并后的表。`runs` 中的条目按输出列表设计，为后续“每个源文件一个输出”的批处理工具保留结构，而不是把输出写死成单个路径。

## 数据存储

数据目录：

- Windows：`%AppData%\FieldGo`
- macOS：`~/Library/Application Support/FieldGo`
- Linux：`$XDG_CONFIG_HOME/FieldGo`（通常是 `~/.config/FieldGo`）

测试或便携场景可用 `FIELDGO_DATA_DIR` 覆盖。

```text
<data>/
  app.json                     全局外观与界面缩放
  tools/
    table-convert/             表格转换工具
      workspace.json           当前项目、页签和示例状态
      projects/                批处理项目，每个项目一个 JSON
        default.json
      rules/                   可复用规则集，每套一个 JSON
      runs/                    导出运行记录
    stand-query/               stand_query 生成工具
      config.json              LLM、协议路径、语言与列映射配置（含本机 API Key）
      protocol.json            导入的 intent_protocol.json（可选）
      cache.jsonl              内容哈希结果缓存
      workspace.json / projects/ / runs/
  legacy/                      旧版扁平文件迁移后的归档
```

所有文档都带 `schema` 字段并使用原子写入（先写临时文件，再重命名），不会留下半份设置或项目文件。

### app.json

```json
{
  "schema": "fieldgo/settings@2",
  "zoom": 1.25,
  "appearance": "dark",
  "tool": "stand-query"
}
```

`zoom` 为 0.5–2.0；`appearance` 为 `system`、`light` 或 `dark`；`tool` 为上次使用的工具（`table-convert` 或 `stand-query`，缺省为 `table-convert`）。

### workspace.json

```json
{
  "schema": "fieldgo/workspace@2",
  "active_project": "default",
  "tab": 1,
  "sample": "customer"
}
```

### projects/default.json

```json
{
  "schema": "fieldgo/project@2",
  "id": "default",
  "name": "表格转换",
  "tool": "table-convert",
  "inputs": ["D:/data/订单.xlsx", "D:/data/退款.xlsx"],
  "merge": "append",
  "rule_set": "builtin:fullchain",
  "created_at": "2026-12-13T17:24:03+08:00",
  "updated_at": "2026-12-14T09:26:00+08:00"
}
```

`merge` 为 `append`（追加行）或 `rows`（按行号横向合并）；`rule_set` 指向内置规则或规则库中的 ID。

### runs/<id>.json

```json
{
  "schema": "fieldgo/run@2",
  "id": "run-20261214T092600.123456789-1",
  "project": "default",
  "tool": "table-convert",
  "status": "ok",
  "started_at": "2026-12-14T09:26:00+08:00",
  "finished_at": "2026-12-14T09:26:01+08:00",
  "items": [
    {
      "inputs": ["D:/data/订单.xlsx", "D:/data/退款.xlsx"],
      "output": "D:/data/订单_新表.xlsx",
      "rows": 1280,
      "issues": 3
    }
  ]
}
```

`status` 为 `ok`、`partial` 或 `failed`。

## 规则集 schema

规则集使用 `fieldgo/rules@2`。规则按**表头名称**引用源字段，因此与文件路径无关；换表后只要列名一致即可复用。

```json
{
  "schema": "fieldgo/rules@2",
  "id": "fullchain",
  "name": "全链路表格转换",
  "description": "服务、意图与全链路字段的标准化输出",
  "created_at": "2026-12-13T17:53:16+08:00",
  "updated_at": "2026-12-14T09:20:00+08:00",
  "source_fields": ["能力", "intent标注", "service标注", "type", "text"],
  "rules": [
    {
      "id": "r1",
      "source": "能力",
      "target": "能力分类",
      "type": "text",
      "transform": "none"
    },
    {
      "id": "r2",
      "source": "intent标注",
      "target": "三级功能点",
      "transform": "map",
      "params": {
        "map_entries": [
          { "old": "open_music", "new": "打开音乐" }
        ]
      }
    }
  ]
}
```

字段说明：

- `schema`：文档格式标识；未知 schema 会被拒绝。
- `id`：规则集稳定性标识，默认取文件名。
- `name` / `description`：展示名与说明。
- `created_at` / `updated_at`：创建与最后写入时间，自动维护。
- `source_fields`：由规则实际引用推导出的源字段清单，写入文件供外部工具和审阅使用；应用自动套用规则时会实时重算引用字段，不依赖这个快照。
- `rules`：有序规则列表，每条规则生成一个输出字段。

规则对象：

- `id`：规则内唯一 ID，缺失或重复时自动补成 `r1`、`r2`……
- `source`：源字段名，可为空（常量列）。
- `target`：输出字段名。
- `type`：可选的声明式输出类型（`text` / `integer` / `number` / `date` / `boolean`）；当前引擎不做类型强转，保留用于下游消费和规则审阅。
- `transform`：转换类型，空值按 `none` 处理。
- `params`：当前转换读取的参数。

规则集提供 `Validate()`，检查空输出名、重复输出名、重复规则 ID、未知转换类型、未知声明类型，以及非法的 JSON key / value 映射；编辑器允许保存草稿，应用在自动套用规则前会执行这些检查并核对引用字段是否存在。

### 旧格式迁移

- v1 的 `{"app":"fieldgo","version":1,...}` 仍可读取。
- 裸 JSON 数组（只含规则）仍可读取。
- 旧的 `secondary` 字段会合并进 `params.concat_fields`。
- v1 规则里的 `type` 会原样保留为声明式输出类型。
- 旧的 `params.json_mapping` 仅在**每个值都是不重复的裸字段名**时转换为 `params.json_fields` + `params.json_keys`；带引号的字面量（如 `status="固定"`）和重复引用同一字段的映射会原样保留，避免丢失字面量或重复 key 的语义。
- 旧数据布局会在启动时迁移：`settings.json` → `app.json`，`session.json` → 工具工作区 + 默认项目，旧的 `workspace.json` / `projects/` / `library/rules/` / `runs/` → `tools/table-convert/`，旧文件归档到 `legacy/`。

## 运行

需要 Go 1.27+。

```sh
go run .
```

开发时使用 MyGo 热重载：

```sh
go tool mygo dev
```

打包：

```sh
go tool mygo build
```

产物在 `build/`。也可以直接构建便携单文件：

```sh
go build -trimpath -ldflags "-s -w -H=windowsgui" -o build/FieldGo.exe .
```

Windows 图标由 `rsrc_windows_amd64.syso` 嵌入；更换 `resources/icon.ico` 后重新生成：

```sh
go run github.com/akavel/rsrc@latest -ico resources/icon.ico -o rsrc_windows_amd64.syso
```

## 测试

```sh
go test ./...
```

覆盖范围：

- CSV 引号、BOM、分隔符与编码（UTF-8 / UTF-16 / GB18030）
- JSONL / JSON 数组导入与文本导出
- XLSX 写入后回读
- 模板、比较、JSON key 映射、值映射、日期、数字、拆分、多列拼接
- 规则集 v2 往返、v1 迁移、规则 ID 稳定化与校验
- 存储布局、项目/运行记录读写、旧数据迁移
- 原生 UI 的规则菜单、设置、会话恢复、窄窗口布局和交互

## 结构

```text
main.go                    窗口、尺寸、运行时图标
internal/app/              原生 UI：布局、规则卡片、设置、动作
internal/app/settings.go   缩放 / 外观设置读写
internal/converter/        与 UI 无关的解析、转换、导出
internal/converter/ruleset.go  规则集 v2 schema、校验与迁移
internal/store/            版本化数据布局、项目/运行记录与迁移
examples/                  示例规则（可导入）
resources/icon.png         应用图标
resources/icon.ico         Windows 图标
rsrc_windows_amd64.syso    exe 图标资源
```

## 实现选择

- **规则编译一次，单元格复用**：字段索引、值映射、模板段、JSON 键在 `Compile` 时准备好；每个单元格不再查字段、重新拆映射行或解析模板。
- **预览与导出分离**：编辑规则只转换前 100 行；导出才遍历全部数据，并在后台 goroutine 中执行，避免阻塞 UI。
- **Excel 流式写出**：`excelize.StreamWriter` 逐行写入，大表不需要先构造完整工作簿。
- **不复制整表**：转换结果按行生成，CSV / JSONL 边转换边写；只有预览的 100 行保留在内存中。
- **原生 UI 虚拟化表格**：源表与预览表只构建视口内的单元格。
- **用户规则去抖保存**：编辑后 450 ms 写入规则库，切换规则或关闭窗口前再冲刷一次。
- **版本化文档 + 原子写入**：所有 JSON 带 schema，写入经过临时文件和重命名。
- **旧布局自动迁移**：迁移只执行一次，原文件归档到 `legacy/`，不静默丢弃。

## 后续工具

工具切换入口已经在标题栏左侧。表格批处理工具集后续会加入更多基于同一项目/规则/运行模型的处理工具；当前版本只注册并实现了「表格转换」，不会用占位工具冒充可用功能。
