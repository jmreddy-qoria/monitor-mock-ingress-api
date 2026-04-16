# Mock API Server for Safeguarding Client

A Go-based mock API server that implements all the APIs used by the Safeguarding Monitor Client.

## API Endpoints

### 1. POST `/api/screening/v1/signal/sendText`
Sends text capture data to the server.

**Request Body:**
```json
{
  "Message": "captured text",
  "Username": "user",
  "WindowsDomain": "domain",
  "Starttime": 1234567890.123,
  "ProcessName": "notepad.exe",
  "ExeName": "C:\\Windows\\notepad.exe",
  "OrgID": "org-123",
  "Hostname": "COMPUTER-01",
  "WindowTitle": "Untitled - Notepad",
  "ClientVersion": "1.0.0",
  "Trigger": "Tab",
  "IPs": [
    {"IP": "192.168.1.100", "MAC": "00:11:22:33:44:55"}
  ],
  "OSVersion": "Windows 10"
}
```

**Response:**
- `200 OK` - Text capture received (if message doesn't contain flagged keywords)
- `302 Found` - Returns 302 status when message contains flagged keywords (bullying, terrorism, porn, or suicide). Client will see this and make a POST to `sendTextAndFile` endpoint.
- `402 Payment Required` - License expired/invalid
- `413 Payload Too Large` - Request body too large
- `503 Service Unavailable` - Server error (if error simulation enabled)

**Note:** When keywords are detected, the server simply returns `302 Found` status code (no Location header). The client receives this status code and decides what to do (typically handled by `Process302()` in the client code which makes a POST to `sendTextAndFile`).

### 2. POST `/api/screening/v1/signal/sendTextAndFile`
Sends text capture data along with a screenshot image.

**Request Body:**
Same as `sendText` plus:
```json
{
  "File": "base64-encoded-image-data",
  "FileContentType": "image/jpg"
}
```

**Response:**
- `200 OK` - Success
- `402 Payment Required` - License expired/invalid
- `413 Payload Too Large` - Request body too large
- `503 Service Unavailable` - Server error

### 3. POST `/api/client/v1/update/check`
Checks for available software updates.

**Request Body:**
```json
{
  "OrgID": "org-123",
  "HostName": "COMPUTER-01",
  "WindowsDomain": "domain",
  "OSVersion": "Windows 10",
  "LastSuccessfulSignal": 1234567890.123,
  "IPs": [
    {"IP": "192.168.1.100", "MAC": "00:11:22:33:44:55"}
  ],
  "ClientVersion": "1.0.0"
}
```

**Response:**
```json
{
  "UpdateAvailable": false,
  "Message": "No updates available"
}
```

Or if update is available:
```json
{
  "UpdateAvailable": true,
  "Version": "2.0.0",
  "DownloadURL": "https://example.com/update.exe",
  "FileHash": "abc123..."
}
```

## Configuration

The server can be configured using environment variables:

- `PORT` - Server port (default: `8080`)
- `REQUIRE_API_KEY` - Require API key validation (default: `true`)
- `API_KEY` - Valid API key (default: `test-api-key-12345`)
- `SIMULATE_ERRORS` - Enable error simulation (default: `false`)
- `ERROR_RATE` - Error rate 0.0-1.0 when simulating errors (default: `0.0`)
- `UNLICENSED_ORG_IDS` - Comma-separated list of unlicensed OrgIDs (default: empty)
- `MAX_PAYLOAD_SIZE` - Maximum payload size in bytes (default: 10485760 = 10MB)
- `SKIP_REDIRECT` - If true, sendText returns 200 instead of 302 redirect (useful for Postman testing) (default: `false`)

## Running the Server

### Basic usage:
```bash
go run main.go
```

### With custom configuration:
```bash
PORT=9090 API_KEY=my-secret-key go run main.go
```

### Simulate unlicensed organization:
```bash
UNLICENSED_ORG_IDS=org-123,org-456 go run main.go
```

### Enable error simulation:
```bash
SIMULATE_ERRORS=true ERROR_RATE=0.1 go run main.go
```

## Testing

### Test sendText endpoint:
```bash
curl -X POST http://localhost:8080/api/screening/v1/signal/sendText?key=test-api-key-12345 \
  -H "Content-Type: application/json" \
  -d '{
    "Message": "test message",
    "Username": "testuser",
    "WindowsDomain": "testdomain",
    "Starttime": 1234567890.123,
    "ProcessName": "notepad.exe",
    "ExeName": "C:\\Windows\\notepad.exe",
    "OrgID": "org-123",
    "Hostname": "TEST-PC",
    "WindowTitle": "Test Window",
    "ClientVersion": "1.0.0",
    "Trigger": "Tab",
    "IPs": [{"IP": "192.168.1.1", "MAC": "00:11:22:33:44:55"}],
    "OSVersion": "Windows 10"
  }'
```

### Test sendTextAndFile endpoint:
```bash
curl -X POST http://localhost:8080/api/screening/v1/signal/sendTextAndFile?key=test-api-key-12345 \
  -H "Content-Type: application/json" \
  -d '{
    "Message": "test message",
    "Username": "testuser",
    "WindowsDomain": "testdomain",
    "Starttime": 1234567890.123,
    "ProcessName": "notepad.exe",
    "ExeName": "C:\\Windows\\notepad.exe",
    "OrgID": "org-123",
    "Hostname": "TEST-PC",
    "WindowTitle": "Test Window",
    "ClientVersion": "1.0.0",
    "Trigger": "Tab",
    "IPs": [{"IP": "192.168.1.1", "MAC": "00:11:22:33:44:55"}],
    "OSVersion": "Windows 10",
    "File": "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
    "FileContentType": "image/jpg"
  }'
```

### Test checkSoftwareUpdate endpoint:
```bash
curl -X POST http://localhost:8080/api/client/v1/update/check?key=test-api-key-12345 \
  -H "Content-Type: application/json" \
  -d '{
    "OrgID": "org-123",
    "HostName": "TEST-PC",
    "WindowsDomain": "testdomain",
    "OSVersion": "Windows 10",
    "LastSuccessfulSignal": 1234567890.123,
    "IPs": [{"IP": "192.168.1.1", "MAC": "00:11:22:33:44:55"}],
    "ClientVersion": "1.0.0"
  }'
```

## Health Check

```bash
curl http://localhost:8080/health
```

## Notes

- The server logs all incoming requests to stdout
- API key validation can be disabled by setting `REQUIRE_API_KEY=false`
- The server mimics the behavior of the real API, including redirects (302) from `sendText` to `sendTextAndFile`
- Error simulation can be enabled for testing client retry logic
- Unlicensed organizations will receive 402 status codes

## Connecting the Windows Client

See [CLIENT_SETUP.md](CLIENT_SETUP.md) for detailed instructions on how to configure the Windows client to connect to this mock server.

Quick setup:
1. Modify `ConcentratorClient.cpp` to use `http://localhost:8080` instead of the cloud URL
2. Run `setup-test.ps1` as Administrator to configure registry
3. Start the mock server with matching API key
4. Rebuild and run the client
