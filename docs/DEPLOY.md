# 医疗设备故障预测系统 - 部署指南

## 环境要求

- Go 1.21+
- Docker & Docker Compose（可选，用于容器化部署）
- 4GB+ RAM
- Linux/macOS/Windows

## 部署方式

### 方式一：直接部署

#### 1. 编译

```bash
# 克隆仓库
git clone <repository>
cd equipment-predictor

# 编译 CLI
go build -o equipment-predictor ./cmd/cli

# 编译 API 服务
go build -o equipment-predictor-api ./cmd/api
```

#### 2. 准备数据

将设备台账、维修记录、备件库存整理为 CSV 格式：

- `equipment.csv`：设备台账（id, name, dept, mtbf_hours, category）
- `maintenance_records.csv`：维修工单（id, equipment_id, failure_time, repair_duration_hours, spare_parts_used, cost）
- `spare_parts.csv`：备件库存（id, name, equipment_id, min_stock, current_stock, lead_time_days, unit_cost）

#### 3. 运行

```bash
# CLI 模式
./equipment-predictor \
  --equipment data/sample/equipment.csv \
  --maintenance data/sample/maintenance_records.csv \
  --spares data/sample/spare_parts.csv \
  --days-ahead 30 \
  --format all \
  --output-dir output/

# API 模式
./equipment-predictor-api --port 8080
```

### 方式二：Docker 部署

#### 1. 构建镜像

```bash
docker build -t equipment-predictor .
```

#### 2. 启动服务

```bash
# 使用 docker-compose
docker-compose up -d

# 或手动启动
docker run -d -p 8080:8080 \
  -v $(pwd)/data/sample:/app/data/sample:ro \
  -v $(pwd)/output:/app/output \
  equipment-predictor api --port 8080
```

#### 3. 验证

```bash
# 检查健康状态
curl http://localhost:8080/api/health

# 查看工单列表
curl http://localhost:8080/api/workorders
```

## 企业微信嵌入

可将 API 集成到企业微信「机器人」或「网页应用」：

### 方式一：机器人卡片

```json
{
  "msgtype": "markdown",
  "markdown": {
    "content": "**设备预警**\n\n🟠 麻醉机（eq003）- 优先级：高\n- 故障概率：65%\n- 预测故障时间：3天内\n- 建议：检查麻醉机蒸发器"
  }
}
```

### 方式二：自建应用

在企业微信管理后台创建自建应用，配置「请求网址」获取工单数据。

## API 文档

### 端点列表

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/workorders` | 获取所有预防性维护工单 |
| GET | `/api/alerts` | 获取配件补货预警列表 |
| GET | `/api/health` | 获取设备健康状态概览 |
| GET | `/api/equipment/:id` | 获取单台设备详情 |

### 请求示例

```bash
# 获取工单列表
curl http://localhost:8080/api/workorders

# 获取设备健康状态
curl http://localhost:8080/api/health

# 获取指定设备详情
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

## 故障排查

### 常见问题

**Q: 运行时报「文件不存在」错误**
```
A: 检查 CSV 文件路径是否正确，确保文件存在于指定目录。
```

**Q: API 启动失败，端口被占用**
```
A: 使用 --port 指定其他端口，或杀死占用进程：lsof -i :8080
```

**Q: 输出的工单列表为空**
```
A: 检查维修记录数据是否足够（至少需要 3 条以上才能计算 MTBF）。
```

**Q: Docker 构建失败**
```
A: 确保 Docker 版本 >= 20.10，检查 go.mod 是否完整。
```

### 日志

运行时产生的日志会输出到控制台。Docker 环境下挂载 `logs/` 目录以便持久化：

```bash
docker run -v $(pwd)/logs:/app/logs ...
```

## 性能优化

- 数据量 > 10000 条时，建议增加内存至 8GB+
- 使用 `--days-ahead 7` 减少预测范围以提升速度
- 定期清理 `output/` 目录中的历史报告

## 安全建议

- API 服务建议在内网环境运行，不暴露公网
- 如需认证，可在反向代理层配置 Basic Auth
- 敏感数据（备件成本等）可通过环境变量注入，避免明文配置