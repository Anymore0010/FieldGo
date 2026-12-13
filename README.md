# FieldGo

FieldGo 是一个本地运行的表格字段转换工具。导入 Excel、CSV 或 JSONL，按「源字段 → 转换规则 → 新表」配置映射，实时预览结果，再导出为 Excel、CSV 或 JSONL。规则自动保存在应用数据中，下次打开或导入同列表格时直接复用；也可以导出 / 导入规则文件。

界面使用 [MyGo](https://mygo.run) 的原生 UI（GPU 绘制），**没有 webview，也没有前端构建**；单个 Go 可执行文件即可运行。

## 功能

- **输入格式**：`.xlsx` / `.xlsm` / `.xltx` / `.xls` / `.csv` / `.tsv` / `.jsonl` / `.ndjson` / `.json`。
- **输出格式**：`.xlsx`、`.csv` / `.tsv`、`.jsonl` / `.json`。
- **14 种转换**：原样、去空白、压缩空白、大小写、仅保留数字、数值清洗、日期格式化、值映射、拆分、合并字段、模板拼接、常量、比较、组合为 JSON。
- **类型化输出**：目标类型可为文本、整数、小数、日期、布尔。写出 Excel / JSONL 时数字和布尔保持真实类型，而不是文本。
- **规则自动持久化**：当前规则自动写入应用数据目录；导入新表格时，若列名匹配会自动套用上次规则。
- **规则导入 / 导出**：把规则导出为 `*_规则.json`，或从文件导入，便于备份和跨机器复用。
- **预设**：客户订单示例、恢复默认规则、上次规则；业务字段映射由用户自己配置并保存。
- **连续横向页面**：`原表 | 转换规则 | 新表` 在同一个横向滚动面上；顶部「原表 / 新表」tab 平滑滚动到两侧，规则区固定在中间、宽度不随 tab 改变。
- **自绘顶部区域**：MyGo 原生绘制标题栏（品牌、文件、规则下拉框、打开/导出、窗口按钮）和 tab 条，不使用系统标题栏与菜单栏；窄窗口会自动收起文字按钮和文件信息，窗口按钮始终保留。
- **设置页**：自定义界面缩放（50%–200%，可输入任意值、拖动滑块或点预设），支持跟随系统 / 浅色 / 深色外观，并保存到应用数据。
- **实时校验**：预览只转换前 100 行，统计问题数与通过率；导出时再转换全部行。

## 截图

运行后打开的是客户订单示例：

```text
FieldGo | 文件          规则 ▾  打开  导出  设置  帮助  — □ ×
原表 | 新表                                   规则自动保存在应用数据中
────────────────────────────────────────────────────────────────────
[原表]              [源字段 | 转换规则]              [新表]
```

规则卡片包含：转换方式、来源字段 → 目标字段、目标类型、转换参数、示例值。字段列表会显示每个字段被多少条规则引用，点击字段会高亮相关规则。

## 设置与规则存储

设置页支持界面缩放与外观模式，保存在同一应用数据目录的 `settings.json`：

```json
{ "zoom": 1.25, "appearance": "dark" }
```

`zoom` 是 0.5–2.0 的比例，`appearance` 为 `system`、`light` 或 `dark`。

当前规则自动保存在 MyGo 的应用数据目录：

- Windows：`%AppData%\FieldGo\rules.json`
- macOS：`~/Library/Application Support/FieldGo/rules.json`
- Linux：`$XDG_CONFIG_HOME/FieldGo/rules.json`（通常是 `~/.config/FieldGo/rules.json`）

导入新表格时，如果保存的规则能覆盖新表的全部来源字段，就自动套用；否则使用“每个字段原样复制”的默认规则。标题栏的**规则**下拉框里有“导出规则 / 导入规则 / 客户订单示例 / 恢复默认规则 / 上次规则”。

规则文件是可读的 JSON：

```json
{
  "app": "fieldgo",
  "version": 1,
  "name": "示例规则",
  "saved_at": "2026-12-13T16:00:00+08:00",
  "rules": [
    {
      "id": "r1",
      "source": "金额",
      "target": "金额_数值",
      "type": "number",
      "transform": "number"
    }
  ]
}
```

字段按**表头名称**引用，所以规则文件与具体文件路径无关；换表后只要列名一致就能直接复用。缺失的列不会让整份规则失效，而是在对应单元格显示校验问题。

## 运行

需要 Go 1.27+。

```sh
go run .
```

开发时用 MyGo 的热重载：

```sh
go tool mygo dev
```

打包：

```sh
go tool mygo build
```

产物在 `build/`。也可以直接构建便携单文件：

```sh
go build -trimpath -ldflags "-s -w -H=windowsgui" -o fieldgo.exe .
```

Windows 图标由 `rsrc_windows_amd64.syso` 嵌入；更换 `resources/icon.ico` 后重新生成：

```sh
go run github.com/akavel/rsrc@latest -ico resources/icon.ico -o rsrc_windows_amd64.syso
```

## 测试

```sh
go test ./...
```

转换器测试覆盖：

- CSV 引号、BOM、分隔符与编码（UTF-8 / UTF-16 / GB18030）
- JSONL / JSON 数组导入与类型化导出
- XLSX 写入后回读
- 模板、比较、JSON 映射、值映射、日期、数字、拆分、合并
- 规则文件序列化、自动持久化与兼容性判断

## 结构

```text
main.go                    窗口、尺寸、运行时图标
internal/app/              原生 UI：布局、规则卡片、设置、动作
internal/app/settings.go   缩放 / 外观设置持久化
internal/converter/        与 UI 无关的解析、转换、导出
resources/icon.png         应用图标（与标题栏图标一致）
resources/icon.ico         Windows 图标
rsrc_windows_amd64.syso    exe 图标资源
```

## 一些实现选择

- **单页横向滚动**：三个区域放在同一个横向滚动容器中，tab 通过 `ScrollTo(..., ui.Smooth)` 平滑移动，不重建页面。
- **规则自动保存但去抖**：编辑映射时不会每按一个键就写盘；450 ms 后写入应用数据，关闭窗口时再补一次。
- **规则编译一次，单元格复用**：字段索引、值映射、模板段、JSON 键在 `Compile` 时准备好；每个单元格不再查字段、重新拆映射行或解析模板。
- **预览与导出分离**：编辑规则只转换前 100 行；导出才遍历全部数据，并在后台 goroutine 中执行，避免阻塞 UI。
- **Excel 流式写出**：`excelize.StreamWriter` 逐行写入，大表不需要先构造完整工作簿。
- **CSV 自动识别**：检测逗号 / 制表符 / 分号 / 竖线；UTF-16 与 GB18030 自动解码；导出带 UTF-8 BOM，Excel 直接打开中文不乱码。
- **原生 UI 的虚拟化表格**：原表与预览表只构建视口内的单元格，40 列表格也能横向滚动。
- **缩放与主题即时生效**：设置页直接写 `ui.Context.SetZoom` / `SetTheme(s)`，不重建页面。
- **不复制整表**：转换结果按行生成，CSV / JSONL 边转换边写；只有预览的 100 行保留在内存中。
