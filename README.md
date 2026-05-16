# Neo4j TUI Data Importer

🚀 一个基于 Go 和 Bubble Tea 框架开发的现代化终端 Neo4j 数据导入工具。

## 🛠 技术栈

- **Frontend/UI**: Go Bubble Tea + Lipgloss (终端交互界面)
- **Backend**: Golang 1.22
- **Database**: Neo4j 5.15
- **Parsing**: `excelize` (XLSX), `gocsv` (CSV)

## 🚀 启动指南 (How to Run)

1. 确保已安装并启动 Docker Desktop。
2. 在项目根目录下执行：
   ```bash
   docker compose up --build
   ```
3. 容器启动后，Neo4j 数据库将在后台运行。
4. 由于 TUI 需要交互式终端，请使用以下命令启动导入工具：
   ```bash
   docker compose run --rm importer
   ```

## 🔗 服务地址 (Services)

- **Neo4j Browser**: [http://localhost:7474](http://localhost:7474) (User: `neo4j` / Pass: `password`)
- **Bolt URL**: `bolt://localhost:7687`

## 🧪 核心功能验证 (Verification)

1. **文件选择**: 进入“📁 选择数据文件”，在文件浏览器中选择本地的 CSV 或 XLSX 文件。
2. **数据预览**: 回到主菜单，确认界面下方显示了文件的预览数据（前 5 行）。
3. **字段映射**: 进入“🔗 配置字段映射”，通过键盘方向键选择列，按 `Tab` 切换 Neo4j 中的目标数据类型。
4. **导入执行**: 选择“🚀 执行数据导入”，观察进度条和日志。
5. **数据库验证**: 访问 Neo4j Browser，执行 `MATCH (n:Node) RETURN n` 查看导入的数据。

---

## 🎨 UI/UX 特性

- **现代化风格**: 使用 `lipgloss` 打造的深色系专业终端界面，包含圆角、阴影感及色彩区分。
- **全中文支持**: 所有操作指引、菜单、错误提示均已汉化。
- **即时反馈**: 文件选择后立即显示预览，映射修改实时生效。
- **优雅报错**: 界面内集成了错误捕获机制，不会因为文件格式问题导致程序崩溃。
