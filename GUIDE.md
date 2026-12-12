# Hướng dẫn Thực hành Full Flow DevOps E2E Lab

Thư mục này chứa 1 project Go hoàn chỉnh để bạn tự gõ lệnh thực hành **tất cả 11 kỹ năng DevOps** từ máy local lên GitHub và Cloud/K8s.

---

## Bước 1: Chạy Go app & Unit Test (Nền tảng)
Mở terminal tại thư mục project:
```bash
cd /Users/haopham/go-playground/devops-e2e-lab

# 1. Chạy unit test & kiểm tra lỗi tĩnh
go vet ./...
go test -v -race ./...

# 2. Chạy server ở local
go run .
```
Mở terminal thứ 2 để gọi thử API & xem JSON log ở terminal 1:
```bash
curl -i http://localhost:8080/healthz
curl -X POST http://localhost:8080/items -d '{"name":"hoc-devops"}'
curl http://localhost:8080/items
curl http://localhost:8080/metrics
```
> **Bài tập Linux/CLI:** Thử tìm process đang chiếm port `8080` bằng `lsof -i :8080`, rồi kill nhẹ nhàng bằng `kill -15 <PID>` để thấy server chạy **graceful shutdown** (`server_shutting_down`).

---

## Bước 2: Build Docker Multi-stage, Compose & Debug
```bash
# 1. Build image & kiểm tra dung lượng (rất nhẹ vì dùng multi-stage alpine)
docker build -t devops-e2e-lab:local .
docker images devops-e2e-lab:local

# 2. Chạy cả App + Prometheus bằng Docker Compose
docker compose up -d --build

# 3. Kiểm tra trạng thái HEALTHCHECK (đợi ~10s sẽ thấy (healthy))
docker ps
docker compose logs -f app
```
Mở trình duyệt vào Prometheus tại `http://localhost:9090`, gõ thử query `http_requests_total` để xem metric từ app Go.

**Bài tập tự tạo lỗi để debug:**
```bash
# Chạy bash healthcheck script
chmod +x scripts/healthcheck.sh
./scripts/healthcheck.sh http://localhost:8080/healthz

# Giả lập app bị lỗi 503 để xem Docker healthcheck & script phản ứng ra sao:
SIMULATE_UNHEALTHY=true PORT=8081 go run . &
./scripts/healthcheck.sh http://localhost:8081/healthz
# Sau khi thấy FAIL, tắt process port 8081 và dọn compose:
kill %1 || true
docker compose down
```

---

## Bước 3: Đẩy lên GitHub & Chạy Full CI/CD (Git + CI/CD + Security)
1. Tạo 1 repo mới (public hoặc private) trên GitHub tên `devops-e2e-lab`.
2. Trên GitHub vào **Settings → Environments** tạo 2 environment: `staging` và `production` (ở `production`, bật **Required reviewers** và chọn chính tài khoản của bạn để làm **Manual Approval**).
3. Khởi tạo Git và push lên nhánh `main`:
```bash
git init -b main
git add .
git commit -m "chore: init devops e2e lab"
git remote add origin https://github.com/<USERNAME>/devops-e2e-lab.git
git push -u origin main
```
4. Tạo nhánh `feature/test-ci` và mở **Pull Request (PR)** để tập quy trình Git chuẩn:
```bash
git checkout -b feature/test-ci
echo "# test" >> README.md
git add README.md
git commit -m "docs: test CI pipeline on PR"
git push -u origin feature/test-ci
```
5. Vào tab **Actions** trên GitHub xem pipeline chạy: `test` → `secret-scan (Gitleaks)` → `build-and-scan (Trivy)` → `deploy-staging` → chờ bạn bấm **Review deployments** ở `deploy-prod`.
6. Tập **Rollback**: Vào tab **Actions → CI/CD Pipeline → Run workflow**, nhập `rollback_tag` là `sha-...` của lần chạy trước.

---

## Bước 4: Thực hành IaC / Terraform (AWS)
Cài Terraform (`brew install terraform`) rồi chạy kiểm tra bộ code trong `infra/`:
```bash
cd infra
terraform init -backend=false
terraform fmt -check
terraform validate
```
*(Nếu bạn có AWS CLI đã cấu hình credentials, bỏ `-backend=false` và chạy `terraform plan` để xem Terraform dự kiến tạo VPC, Subnet, IGW, Route Table và Security Group như thế nào).*

---

## Bước 5: Thực hành Kubernetes & GitOps
Nếu máy có `kubectl` (hoặc bật Kubernetes trong Docker Desktop / cài `kind`):
```bash
cd /Users/haopham/go-playground/devops-e2e-lab

# Kiểm tra cú pháp manifest không cần cluster
kubectl apply -f k8s/ --dry-run=client

# Nếu có cluster local (Docker Desktop K8s / kind / minikube):
kubectl apply -f k8s/
kubectl get pods
kubectl describe pod -l app=devops-e2e-app
kubectl logs -l app=devops-e2e-app
```

---

## Bước 6: Ôn SRE & Runbook
Đọc lại file `docs/runbook.md` và tự trả lời 2 câu hỏi nghiệm thu:
1. Nếu `SLI Availability` yêu cầu `SLO = 99.9%` một tháng, Error Budget còn lại là bao nhiêu phút?
2. Khi vừa deploy xong mà Grafana báo 5xx tăng vọt, 3 lệnh đầu tiên bạn gõ là gì và bạn làm gì để cứu hệ thống trước khi debug?
