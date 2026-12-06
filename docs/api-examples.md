# API Examples (curl)

Assume the API is running at `http://localhost:8080/api/v1`.

## 1. Health Check
```bash
curl -s http://localhost:8080/api/v1/health | jq
```

## 2. Register & Login
```bash
curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com","password":"password123"}' | jq

TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"password123"}' | jq -r .access_token)

curl -s http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer $TOKEN" | jq
```

## 3. List & Search Published Jobs (Public)
```bash
curl -s "http://localhost:8080/api/v1/jobs?query=devops&location=remote&page=1&page_size=20" | jq

# Second identical request hits Redis cache (visible in backend logs: "cache hit")
curl -s "http://localhost:8080/api/v1/jobs?query=devops&location=remote&page=1&page_size=20" | jq
```

## 4. Get Job Detail
```bash
JOB_ID="<job-uuid>"
curl -s "http://localhost:8080/api/v1/jobs/$JOB_ID" | jq
```

## 5. Apply to a Job (Multipart with optional CV)
```bash
curl -s -X POST "http://localhost:8080/api/v1/jobs/$JOB_ID/apply" \
  -H "Authorization: Bearer $TOKEN" \
  -F "cover_letter=Excited to join the infrastructure team!" \
  -F "cv=@./resume.pdf" | jq
```

## 6. List Own Applications & Withdraw Pending Application
```bash
curl -s http://localhost:8080/api/v1/me/applications \
  -H "Authorization: Bearer $TOKEN" | jq

APP_ID="<application-uuid>"
curl -i -X DELETE "http://localhost:8080/api/v1/me/applications/$APP_ID" \
  -H "Authorization: Bearer $TOKEN"
```
