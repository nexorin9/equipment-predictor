# 医疗设备故障预测与预防性维护排程系统

## 项目简介

本系统基于设备历史维修工单数据，使用指数/泊松分布预测设备故障概率，结合备件库存状态自动生成预防性维护工单和最低库存预警。输出适合值班大屏查看的工单列表，帮助设备科实现从「被动维修」向「主动预防」的转型。

## 核心功能

- **故障率建模**：基于历史维修记录，拟合设备故障间隔时间分布（指数分布），计算 MTBF 和故障率 λ
- **故障概率预测**：预测未来 N 天内各设备的故障概率 P(T ≤ t) = 1 - e^(-λt)
- **备件最低库存计算**：基于故障率和采购交付周期，计算安全库存和补货阈值
- **预防性工单生成**：综合故障预测和库存状态，自动生成带优先级的维护工单
- **多格式输出**：支持控制台彩色输出、CSV、Markdown 报告、HTML 报告
- **轻量级 API**：可选 HTTP 服务，供院内门户或企业微信卡片嵌入调用
- **排队论视角**：M/M/c 排队模型评估当前维修通道能力

## 技术栈

- **语言**：Golang（无外部框架依赖，使用标准库 net/http）
- **CLI 工具**：标准 flag 包
- **输出格式**：ANSI 彩色控制台、CSV、Markdown、HTML
- **可选 API**：net/http 标准库

## 目录结构

```
equipment-predictor/
├── cmd/
│   ├── cli/main.go          # CLI 入口
│   └── api/main.go         # HTTP API 入口
├── internal/
│   ├── loader/              # 数据加载器（CSV）
│   ├── failure/             # 故障率拟合引擎
│   ├── inventory/          # 库存计算器
│   ├── workorder/          # 工单生成器
│   ├── queue/              # 排队论模型
│   └── output/             # 输出格式化器
├── data/
│   └── sample/             # 示例数据
├── docs/                   # 部署文档
├── output/                 # 输出目录
├── .gitignore
├── README.md
├── LICENSE
├── go.mod
└── config.yaml.example
```

## 安装

### 方式一：直接编译

```bash
git clone <repository>
cd equipment-predictor
go build -o equipment-predictor ./cmd/cli
```

### 方式二：Docker 部署

```bash
docker build -t equipment-predictor .
docker run -p 8080:8080 equipment-predictor api --port 8080
```

## 使用示例

### CLI 基本用法

```bash
# 使用示例数据运行
./equipment-predictor \
  --equipment data/sample/equipment.csv \
  --maintenance data/sample/maintenance_records.csv \
  --spares data/sample/spare_parts.csv \
  --days-ahead 30 \
  --format all \
  --output-dir output/
```

### 输出格式

```bash
# 仅控制台输出
./equipment-predictor --equipment data/sample/equipment.csv --maintenance data/sample/maintenance_records.csv --spares data/sample/spare_parts.csv

# 输出 CSV
./equipment-predictor --format csv --output-dir output/

# 输出 HTML 报告
./equipment-predictor --format html --output-dir output/
```

### API 服务模式

```bash
# 启动 API 服务（默认端口 8080）
./equipment-predictor api --port 8080

# 调用示例
curl http://localhost:8080/api/workorders
curl http://localhost:8080/api/alerts
curl http://localhost:8080/api/health
curl http://localhost:8080/api/equipment/eq001
```

### 按科室筛选

```bash
./equipment-predictor --department 放射科 --format console
```

## 配置

系统支持通过 `config.yaml` 配置文件进行全局配置：

```yaml
# 故障预测配置
alert_threshold_days: 30          # 提前多少天预警
service_level_factor: 1.65       # 服务水平系数（95%置信度对应1.65）
default_forecast_days: 30        # 默认预测天数

# API 配置
http_port: 8080                  # API 服务端口
```

## 示例数据

`data/sample/` 目录下包含以下示例数据：

- `equipment.csv`：5 台典型医疗设备（CT、MRI、监护仪、麻醉机、X光机）
- `maintenance_records.csv`：20 条历史维修工单
- `spare_parts.csv`：10 种常见备件库存

## 输出说明

### 工单优先级

| 优先级 | 颜色 | 含义 |
|--------|------|------|
| 5 | 红色 | 紧急：故障概率 > 80% 且备件库存不足 |
| 4 | 橙色 | 高：故障概率 > 60% 或高频故障设备 |
| 3 | 黄色 | 中：故障概率 > 40% |
| 2 | 蓝色 | 低：故障概率 > 20% |
| 1 | 绿色 | 常规：预防性维护 |

### 配件预警

当备件当前库存低于最低库存阈值时，系统会生成补货预警。

## 企业微信嵌入

可将 API 集成到企业微信机器人或自建应用，实现设备预警推送。

### 机器人卡片推送示例

```bash
curl -X POST "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=YOUR_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "msgtype": "markdown",
    "markdown": {
      "content": "**设备预警**\n\n🟠 麻醉机（eq003）- 优先级：高\n- 故障概率：65%\n- 预测故障时间：3天内\n- 建议：检查麻醉机蒸发器"
    }
  }'
```

### 数据获取

```bash
WORKORDERS=$(curl -s http://localhost:8080/api/workorders)
ALERTS=$(curl -s http://localhost:8080/api/alerts)
```

### 企业微信应用配置

1. 登录企业微信管理后台 → 应用管理 → 创建自建应用
2. 在「网页授权」或「企业推送」中配置回调地址
3. 调用 `/api/workorders` 和 `/api/alerts` 获取数据
4. 格式化后通过企业微信 API 推送

## API 文档

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/workorders` | 获取所有预防性维护工单 |
| GET | `/api/alerts` | 获取配件补货预警列表 |
| GET | `/api/health` | 获取设备健康状态概览 |
| GET | `/api/equipment/:id` | 获取单台设备详情 |

### 请求示例

```bash
curl http://localhost:8080/api/workorders
curl http://localhost:8080/api/health
curl http://localhost:8080/api/equipment/eq001
```

### 响应示例

```json
{
  "success": true,
  "data": [
    {
      "id": "wo001",
      "equipment_id": "eq003",
      "equipment_name": "麻醉机",
      "type": "PREVENTIVE",
      "priority": 4,
      "due_date": "2026-05-01",
      "description": "预防性维护：检查蒸发器密封性"
    }
  ],
  "timestamp": "2026-04-27T10:00:00+08:00"
}
```

## Docker 部署

### 构建镜像

```bash
docker build -t equipment-predictor .
```

### 启动服务

```bash
docker-compose up -d

docker run -d -p 8080:8080 \
  -v $(pwd)/data/sample:/app/data/sample:ro \
  -v $(pwd)/output:/app/output \
  equipment-predictor api --port 8080
```

### 验证部署

```bash
curl http://localhost:8080/api/health
curl http://localhost:8080/api/workorders
```

## 故障排查

**Q: 运行时报「文件不存在」错误**
A: 检查 CSV 文件路径是否正确。

**Q: API 启动失败，端口被占用**
A: 使用 --port 指定其他端口。

**Q: 输出的工单列表为空**
A: 检查维修记录数据是否足够（至少需要 3 条以上）。

**Q: Docker 构建失败**
A: 确保 Docker 版本 >= 20.10。

## 开发相关

### 运行测试

```bash
go test ./...
```

### 构建

```bash
go build -o equipment-predictor ./cmd/cli
go build -o equipment-predictor-api ./cmd/api
```

## License

MIT License

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAUqvbWW92zabJdCmN3CSwpsVM6sd` |
