# Rakshak AI — BYOC AI PII Reverse-Proxy & India DPDP Rules 2025 Platform

Self-hosted **Go 1.23+ AI PII Reverse-Proxy** + **Python 3.12 ONNX/PyMuPDF Redaction Sidecar** + **Embedded React 19 / Tailwind CSS v4 Control Plane**, engineered for Indian mid-market CTOs, NBFCs, healthtechs, and diagnostic chains ahead of the **13 May 2027** operational DPDP deadline.

## 3-Command Local Launch

```bash
cd web && npm install && npm run build && cd ..
go run ./cmd/rakshak
# Open http://127.0.0.1:8080 (console) or http://127.0.0.1:8080/privacy-portal
```

## 1-Line SDK Drop-In

```bash
export OPENAI_BASE_URL=http://127.0.0.1:8080/v1
```

## 48-Hour Client VPC Staging Deployment

```bash
cp deploy/.env.example deploy/.env
# Replace RAKSHAK_MASTER_KEK_HEX, RAKSHAK_HMAC_SECRET, RAKSHAK_SESSION_SECRET, RAKSHAK_ADMIN_API_KEY
docker compose -f deploy/docker-compose.yml up --build -d
```

For AWS Mumbai (`ap-south-1`) RDS PostgreSQL 16, KMS CMK, and S3 Object Lock WORM 365-day archives, see `deploy/terraform/aws-mumbai/main.tf` and `deploy/helm/rakshak/`.
