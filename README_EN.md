# Medical Equipment Failure Prediction and Preventive Maintenance Scheduling System

## Project Overview

This system predicts equipment failure probability using exponential/Poisson distribution models based on historical maintenance records, automatically generates preventive maintenance work orders and minimum inventory alerts based on spare parts stock status. Output is formatted for easy viewing on shift dashboards, helping the equipment department transition from "reactive repairs" to "proactive prevention."

## Core Features

- **Failure Rate Modeling**: Based on historical maintenance records, fit equipment failure interval distributions (exponential distribution), calculate MTBF and failure rate λ
- **Failure Probability Prediction**: Predict failure probability P(T ≤ t) = 1 - e^(-λt) for each equipment over the next N days
- **Minimum Spare Parts Inventory Calculation**: Calculate safety stock and replenishment thresholds based on failure rates and procurement lead times
- **Preventive Work Order Generation**: Automatically generate prioritized maintenance work orders based on failure predictions and inventory status
- **Multi-format Output**: Supports colorful console output, CSV, Markdown reports, and HTML reports
- **Lightweight API**: Optional HTTP service for integration with hospital portals or WeChat Work card embeds
- **Queueing Theory Perspective**: M/M/c queueing model to assess current repair channel capacity

## Tech Stack

- **Language**: Golang (no external framework dependencies, uses standard library net/http)
- **CLI Tool**: Standard flag package
- **Output Formats**: ANSI colored console, CSV, Markdown, HTML
- **Optional API**: net/http standard library

## Directory Structure

```
equipment-predictor/
├── cmd/
│   ├── cli/main.go          # CLI entry point
│   └── api/main.go         # HTTP API entry point
├── internal/
│   ├── loader/              # Data loader (CSV)
│   ├── failure/             # Failure rate fitting engine
│   ├── inventory/          # Inventory calculator
│   ├── workorder/          # Work order generator
│   ├── queue/              # Queueing theory model
│   └── output/             # Output formatter
├── data/
│   └── sample/             # Sample data
├── docs/                   # Deployment documentation
├── output/                 # Output directory
├── .gitignore
├── README.md
├── LICENSE
├── go.mod
└── config.yaml.example
```

## Installation

### Method 1: Direct Build

```bash
git clone <repository>
cd equipment-predictor
go build -o equipment-predictor ./cmd/cli
```

### Method 2: Docker Deployment

```bash
docker build -t equipment-predictor .
docker run -p 8080:8080 equipment-predictor api --port 8080
```

## Usage Examples

### CLI Basic Usage

```bash
# Run with sample data
./equipment-predictor \
  --equipment data/sample/equipment.csv \
  --maintenance data/sample/maintenance_records.csv \
  --spares data/sample/spare_parts.csv \
  --days-ahead 30 \
  --format all \
  --output-dir output/
```

### Output Formats

```bash
# Console output only
./equipment-predictor --equipment data/sample/equipment.csv --maintenance data/sample/maintenance_records.csv --spares data/sample/spare_parts.csv

# CSV output
./equipment-predictor --format csv --output-dir output/

# HTML report output
./equipment-predictor --format html --output-dir output/
```

### API Service Mode

```bash
# Start API service (default port 8080)
./equipment-predictor api --port 8080

# Example calls
curl http://localhost:8080/api/workorders
curl http://localhost:8080/api/alerts
curl http://localhost:8080/api/health
curl http://localhost:8080/api/equipment/eq001
```

### Filter by Department

```bash
./equipment-predictor --department 放射科 --format console
```

## Configuration

The system supports global configuration via `config.yaml`:

```yaml
# Failure prediction configuration
alert_threshold_days: 30          # How many days in advance to alert
service_level_factor: 1.65       # Service level factor (95% confidence = 1.65)
default_forecast_days: 30        # Default forecast period

# API configuration
http_port: 8080                  # API service port
```

## Sample Data

The `data/sample/` directory contains:

- `equipment.csv`: 5 typical medical devices (CT, MRI, patient monitor, anesthesia machine, X-ray machine)
- `maintenance_records.csv`: 20 historical maintenance work orders
- `spare_parts.csv`: 10 common spare parts inventory

## Output Description

### Work Order Priority

| Priority | Color | Meaning |
|----------|-------|---------|
| 5 | Red | Critical: Failure probability > 80% and spare parts stock insufficient |
| 4 | Orange | High: Failure probability > 60% or high-frequency failure equipment |
| 3 | Yellow | Medium: Failure probability > 40% |
| 2 | Blue | Low: Failure probability > 20% |
| 1 | Green | Routine: Preventive maintenance |

### Parts Alerts

When current spare parts inventory falls below the minimum threshold, the system generates a replenishment alert.

## WeChat Work Integration

The API can be integrated with WeChat Work robots or custom apps for equipment alert推送.

### Robot Card Push Example

```bash
curl -X POST "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=YOUR_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "msgtype": "markdown",
    "markdown": {
      "content": "**Equipment Alert**\n\n🟠 Anesthesia Machine (eq003) - Priority: High\n- Failure Probability: 65%\n- Predicted Failure Time: Within 3 days\n- Recommendation: Inspect anesthesia machine vaporizer"
    }
  }'
```

### Data Retrieval

```bash
WORKORDERS=$(curl -s http://localhost:8080/api/workorders)
ALERTS=$(curl -s http://localhost:8080/api/alerts)
```

### WeChat Work App Configuration

1. Log into WeChat Work Admin Console → App Management → Create a custom app
2. Configure callback address in "Web Authorization" or "Enterprise Push"
3. Call `/api/workorders` and `/api/alerts` to fetch data
4. Format and push via WeChat Work API

## API Documentation

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/workorders` | Get all preventive maintenance work orders |
| GET | `/api/alerts` | Get spare parts replenishment alert list |
| GET | `/api/health` | Get equipment health status overview |
| GET | `/api/equipment/:id` | Get details for a single piece of equipment |

### Request Examples

```bash
curl http://localhost:8080/api/workorders
curl http://localhost:8080/api/health
curl http://localhost:8080/api/equipment/eq001
```

### Response Example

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

## Docker Deployment

### Build Image

```bash
docker build -t equipment-predictor .
```

### Start Service

```bash
docker-compose up -d

docker run -d -p 8080:8080 \
  -v $(pwd)/data/sample:/app/data/sample:ro \
  -v $(pwd)/output:/app/output \
  equipment-predictor api --port 8080
```

### Verify Deployment

```bash
curl http://localhost:8080/api/health
curl http://localhost:8080/api/workorders
```

## Troubleshooting

**Q: "File not found" error when running**
A: Check that the CSV file path is correct.

**Q: API fails to start, port is already in use**
A: Use --port to specify a different port.

**Q: Output work order list is empty**
A: Check that maintenance record data is sufficient (at least 3 records required).

**Q: Docker build fails**
A: Ensure Docker version >= 20.10.

## Development

### Run Tests

```bash
go test ./...
```

### Build

```bash
go build -o equipment-predictor ./cmd/cli
go build -o equipment-predictor-api ./cmd/api
```

## License

MIT License