# Testing Mock API Server with Postman

## Common Issues and Solutions

### Both sendText and sendTextAndFile are being called

**Problem:** When testing `sendText` in Postman, you see both endpoints being hit.

**Cause:** Postman automatically follows HTTP redirects (302). The `sendText` endpoint returns a 302 redirect to `sendTextAndFile`, so Postman automatically makes a second request.

**Solutions:**

1. **Disable redirect following in Postman:**
   - Go to Settings → General
   - Uncheck "Automatically follow redirects"
   - Or in the request settings, disable "Follow redirects"

2. **Use SKIP_REDIRECT environment variable:**
   ```bash
   SKIP_REDIRECT=true go run main.go
   ```
   This makes `sendText` return 200 directly instead of 302 redirect.

3. **Test sendTextAndFile directly** instead of sendText if you want to avoid the redirect.

### 405 Method Not Allowed

This error occurs when:
1. **Using GET instead of POST** - All API endpoints require POST method
2. **URL path mismatch** - The path must match exactly

### Correct Postman Setup

#### 1. sendText Endpoint

**Method:** `POST`  
**URL:** `http://localhost:8080/api/screening/v1/signal/sendText?key=test-api-key-12345`

**Headers:**
```
Content-Type: application/json
```

**Body (raw JSON):**
```json
{
  "Message": "test message from postman",
  "Username": "testuser",
  "WindowsDomain": "testdomain",
  "Starttime": 1234567890.123,
  "ProcessName": "notepad.exe",
  "ExeName": "C:\\Windows\\notepad.exe",
  "OrgID": "test-org-123",
  "Hostname": "TEST-PC",
  "WindowTitle": "Test Window",
  "ClientVersion": "1.0.0",
  "Trigger": "Tab",
  "IPs": [
    {
      "IP": "192.168.1.1",
      "MAC": "00:11:22:33:44:55"
    }
  ],
  "OSVersion": "Windows 10"
}
```

**Expected Response:**

If message contains flagged keywords (bullying, terrorism, porn, suicide):
- Status: `302 Found` (redirects to sendTextAndFile)
- Location header: `/api/screening/v1/signal/sendTextAndFile?key=...`

If message does NOT contain flagged keywords:
- Status: `200 OK`
- Body: `{"status": "success", "message": "Text capture received", "note": "No screenshot required - message does not contain flagged keywords"}`

#### 2. sendTextAndFile Endpoint

**Method:** `POST`  
**URL:** `http://localhost:8080/api/screening/v1/signal/sendTextAndFile?key=test-api-key-12345`

**Headers:**
```
Content-Type: application/json
```

**Body (raw JSON):**
```json
{
  "Message": "test message with screenshot",
  "Username": "testuser",
  "WindowsDomain": "testdomain",
  "Starttime": 1234567890.123,
  "ProcessName": "notepad.exe",
  "ExeName": "C:\\Windows\\notepad.exe",
  "OrgID": "test-org-123",
  "Hostname": "TEST-PC",
  "WindowTitle": "Test Window",
  "ClientVersion": "1.0.0",
  "Trigger": "Tab",
  "IPs": [
    {
      "IP": "192.168.1.1",
      "MAC": "00:11:22:33:44:55"
    }
  ],
  "OSVersion": "Windows 10",
  "File": "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
  "FileContentType": "image/jpg"
}
```

**Expected Response:**
- Status: `200 OK`
- Body: `{"status": "success", "message": "Capture received"}`

#### 3. checkSoftwareUpdate Endpoint

**Method:** `POST`  
**URL:** `http://localhost:8080/api/client/v1/update/check?key=test-api-key-12345`

**Headers:**
```
Content-Type: application/json
```

**Body (raw JSON):**
```json
{
  "OrgID": "test-org-123",
  "HostName": "TEST-PC",
  "WindowsDomain": "testdomain",
  "OSVersion": "Windows 10",
  "LastSuccessfulSignal": 1234567890.123,
  "IPs": [
    {
      "IP": "192.168.1.1",
      "MAC": "00:11:22:33:44:55"
    }
  ],
  "ClientVersion": "1.0.0"
}
```

**Expected Response:**
- Status: `200 OK`
- Body: `{"UpdateAvailable": false, "Message": "No updates available"}`

## Troubleshooting

### Check Server is Running

First, test the health endpoint:
```
GET http://localhost:8080/health
```

Should return: `OK`

### Check Root Endpoint

```
GET http://localhost:8080/
```

This will show available endpoints and help debug routing issues.

### Verify Method

**Common mistake:** Using GET instead of POST

- ❌ `GET http://localhost:8080/api/screening/v1/signal/sendText`
- ✅ `POST http://localhost:8080/api/screening/v1/signal/sendText`

### Verify URL Path

The path must match exactly (case-sensitive, no trailing slash):
- ✅ `http://localhost:8080/api/screening/v1/signal/sendText`
- ❌ `http://localhost:8080/api/screening/v1/signal/sendtext` (wrong case)
- ❌ `http://localhost:8080/api/screening/v1/signal/sendText/` (trailing slash)

### Verify API Key

The API key must be in the query string:
- ✅ `http://localhost:8080/api/screening/v1/signal/sendText?key=test-api-key-12345`
- ❌ `http://localhost:8080/api/screening/v1/signal/sendText` (missing key)

Or disable API key requirement:
```bash
REQUIRE_API_KEY=false go run main.go
```

### Check Server Logs

The server logs all requests. Look for:
```
[sendText] Received POST request to /api/screening/v1/signal/sendText
```

If you see a different path or method, that's the issue.

## Postman Collection

You can import this as a Postman collection:

```json
{
  "info": {
    "name": "Mock API Server",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "item": [
    {
      "name": "sendText",
      "request": {
        "method": "POST",
        "header": [
          {
            "key": "Content-Type",
            "value": "application/json"
          }
        ],
        "body": {
          "mode": "raw",
          "raw": "{\n  \"Message\": \"test\",\n  \"Username\": \"user\",\n  \"WindowsDomain\": \"domain\",\n  \"Starttime\": 1234567890.123,\n  \"ProcessName\": \"notepad.exe\",\n  \"ExeName\": \"C:\\\\Windows\\\\notepad.exe\",\n  \"OrgID\": \"test-org-123\",\n  \"Hostname\": \"TEST-PC\",\n  \"WindowTitle\": \"Test\",\n  \"ClientVersion\": \"1.0.0\",\n  \"Trigger\": \"Tab\",\n  \"IPs\": [{\"IP\": \"192.168.1.1\", \"MAC\": \"00:11:22:33:44:55\"}],\n  \"OSVersion\": \"Windows 10\"\n}"
        },
        "url": {
          "raw": "http://localhost:8080/api/screening/v1/signal/sendText?key=test-api-key-12345",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["api", "screening", "v1", "signal", "sendText"],
          "query": [
            {
              "key": "key",
              "value": "test-api-key-12345"
            }
          ]
        }
      }
    }
  ]
}
```

## Quick Test Commands

### Using curl

```bash
# Health check
curl http://localhost:8080/health

# sendText
curl -X POST "http://localhost:8080/api/screening/v1/signal/sendText?key=test-api-key-12345" \
  -H "Content-Type: application/json" \
  -d '{"Message":"test","Username":"user","WindowsDomain":"domain","Starttime":1234567890.123,"ProcessName":"notepad.exe","ExeName":"C:\\Windows\\notepad.exe","OrgID":"test-org-123","Hostname":"TEST-PC","WindowTitle":"Test","ClientVersion":"1.0.0","Trigger":"Tab","IPs":[{"IP":"192.168.1.1","MAC":"00:11:22:33:44:55"}],"OSVersion":"Windows 10"}'
```
