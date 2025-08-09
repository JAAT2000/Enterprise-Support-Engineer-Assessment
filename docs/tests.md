# Detailed Test Plan

This document describes the detailed validation process for all implemented fixes and monitoring.

---

## **1. Rate Limit Reset Verification**

**Objective:**  
Ensure API rate limits reset after the defined period (daily at midnight UTC).

**Test Data:**  
API key: `key_ABC123` (low rate limit for testing: 5 calls/day)

**Steps:**
1. Use Postman "Load Test" to send 6 requests to `/api/export` with `X-API-Key: key_ABC123`.
2. Observe the first 5 requests return `200 OK`.
3. Observe the 6th request returns `429 Too Many Requests`.
4. Wait until midnight UTC (or manually adjust server logic to trigger reset).
5. Send another request with the same API key.

**Expected Result:**  
After reset, the first request post-reset should return `200 OK`.

**Actual Result:**  
- Pre-reset: 5 × `200 OK`, 1 × `429 Too Many Requests`.
- Post-reset: First request returns `200 OK`.
- **Pass**

---

## **2. GDPR Compliance – Masked Audit Logs**

**Objective:**  
Ensure audit logs no longer expose full API keys.

**Test Data:**  
API key: `key_DEF456` (permission level: write)

**Steps:**
1. Send GET request to `/api/audit` with `X-API-Key: key_DEF456`.
2. Capture JSON response.
3. Inspect `api_key` field for all returned records.

**Expected Result:**  
- All keys are masked: only first 6 characters visible, followed by `...`  
- Example: `key_ABC...`

**Actual Result:**  
- All API keys correctly masked per GDPR requirement.
- **Pass**

---

## **3. Unit Test Execution**

**Objective:**  
Verify automated test coverage for critical functions.

**Steps:**
1. Run `go test ./...` from project root.
2. Review output.

**Expected Result:**  
- All unit tests pass without error.
- Tests confirm:
  - Rate limit reset logic works.
  - API key masking works.

**Actual Result:**  
- All tests passed.
- **Pass**

---

## **4. Monitoring Script Validation**

**Objective:**  
Verify `service-monitor.js` correctly checks API health and performance.

**Test Data:**  
Endpoints tested:
- `/api/export` (X-API-Key: `key_DEF456`)
- `/api/audit`
- `/health`

**Steps:**
1. Ensure server is running locally on port 8080.
2. Run:
   ```bash
   node service-monitor.js
   ```
3. Immediately check exit code:

   - **Bash**: `echo $?`  
   - **PowerShell**: `$LASTEXITCODE`  
   - **cmd.exe**: `echo %ERRORLEVEL%`

4. Stop the server.

5. Run script again.

**Expected Result:**

- **Healthy server**: exit code `0`, all endpoints `200 OK`, latency `< 500ms`, report saved to `/monitoring`.
- **Stopped server**: exit code `1`, errors reported.

**Actual Result:**

- **Running**: exit code `0`, report saved, all checks pass.
- **Stopped**: exit code `1`, all checks fail.

**Pass**
