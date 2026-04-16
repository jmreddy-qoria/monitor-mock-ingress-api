# Troubleshooting 401 Unauthorized Error

## Common Causes

### 1. Missing API Key in URL

**Problem:** The API key is not included in the request URL.

**Solution:** Add the API key as a query parameter:
```
http://localhost:8080/api/screening/v1/signal/sendText?key=test-api-key-12345
```

### 2. Wrong API Key

**Problem:** The API key in your request doesn't match what the server expects.

**Check:** Look at the server console when it starts:
```
API Key: test-api-key-12345
```

**Solution:** Use the exact same API key in your request URL.

### 3. API Key in Wrong Location

**Problem:** API key is in headers instead of query parameter.

**Solution:** The server expects the API key in the query string:
- ✅ `?key=test-api-key-12345` (in URL)
- ✅ `X-API-Key: test-api-key-12345` (in header)
- ✅ `Authorization: Bearer test-api-key-12345` (in header)

### 4. Client Using Different API Key

**Problem:** The Windows client is configured with a different API key than the mock server.

**Solution:** 
1. Check the client's registry API key:
   ```powershell
   Get-ItemProperty "HKLM:\SOFTWARE\Smoothwall\Safeguarding Client" | Select-Object ApiKey
   ```

2. Start the mock server with the same API key:
   ```bash
   API_KEY=<client-registry-api-key> go run main.go
   ```

## Debugging Steps

### Step 1: Check Server Logs

When you make a request, the server logs will show:
```
[sendText] API key provided: 'your-key' (expected: 'test-api-key-12345')
[sendText] Query params: map[key:[your-key]]
```

This tells you:
- What API key was received
- What API key the server expects
- All query parameters

### Step 2: Verify Server Configuration

Check the server startup logs:
```
Mock API Server starting on port 8080
API Key: test-api-key-12345
Require API Key: true
  → Use query parameter: ?key=test-api-key-12345
```

### Step 3: Test with curl

Test the endpoint directly:
```bash
curl -X POST "http://localhost:8080/api/screening/v1/signal/sendText?key=test-api-key-12345" \
  -H "Content-Type: application/json" \
  -d '{"Message":"test","Username":"user",...}'
```

### Step 4: Disable API Key Validation (for testing only)

If you just want to test without API keys:
```bash
REQUIRE_API_KEY=false go run main.go
```

## Quick Fixes

### Fix 1: Use Default API Key
```bash
# Start server with default key
go run main.go

# Use this URL:
http://localhost:8080/api/screening/v1/signal/sendText?key=test-api-key-12345
```

### Fix 2: Match Client's API Key
```bash
# Get client's API key from registry, then:
API_KEY=<client-api-key> go run main.go
```

### Fix 3: Disable Validation
```bash
REQUIRE_API_KEY=false go run main.go
```

## Example Error Response

When you get 401, the server returns:
```json
{
  "error": "Unauthorized",
  "message": "Invalid or missing API key",
  "hint": "Provide API key as query parameter: ?key=test-api-key-12345"
}
```

Check the server console for detailed logs showing what was provided vs. what was expected.
