# Runbook — devops-e2e-app

## 1. SLI / SLO & Error Budget
* **SLI (Availability):** Tỷ lệ HTTP requests trả về non-5xx trên tổng số requests (`1 - http_request_errors_total / http_requests_total`).
* **SLO:** `99.9%` trong chu kỳ 30 ngày.
* **Error Budget:** `0.1%` (~43.2 phút downtime/tháng). Nếu cạn budget → đóng băng feature deploy, ưu tiên sửa độ ổn định.

---

## 2. Sự cố 1: API trả lỗi `502 / 503` hàng loạt sau deploy
* **Triệu chứng:** Cảnh báo Prometheus/Grafana báo 5xx > 5% hoặc `/healthz` trả `503`.
* **Kiểm tra nhanh (3 phút đầu):**
  ```bash
  kubectl get pods -l app=devops-e2e-app
  kubectl logs -l app=devops-e2e-app --tail=100
  ```
* **Mitigation (Cứu lửa trước):**
  1. Nếu lỗi xảy ra ngay sau khi vừa deploy → **Rollback ngay**:
     * GitOps: `git revert <commit-doi-tag>` và push lên repo manifest để ArgoCD sync lại bản cũ.
     * Hoặc GitHub Actions: chạy `workflow_dispatch` nhập `rollback_tag` của bản ổn định trước đó.
  2. Nếu chỉ 1 pod bị treo → `kubectl rollout restart deployment/devops-e2e-app`.

---

## 3. Sự cố 2: Pod bị `CrashLoopBackOff` hoặc `OOMKilled`
* **Kiểm tra:**
  ```bash
  kubectl describe pod <pod-name>
  kubectl logs <pod-name> -p   # Xem log của container trước khi bị crash
  ```
* **Xử lý:**
  * `OOMKilled` (Exit Code 137): tăng `resources.limits.memory` trong `k8s/deployment.yaml` hoặc rollback bản code gây rò rỉ RAM.
  * Thiếu biến môi trường / sai config: kiểm tra `k8s/configmap.yaml` và Secret.
