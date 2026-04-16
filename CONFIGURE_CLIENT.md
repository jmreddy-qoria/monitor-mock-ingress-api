# Configuring Client to Use Mock API Server

This guide shows how to use the `configure-local-build.ps1` script to set up the client for mock API server testing.

## Quick Setup

### Step 1: Modify Client Code

Edit `sw-safeguarding-client-common/ConcentratorClient.cpp` around line 31:

**Change:**
```cpp
return L"https://" + glsHash + L"-mms.smoothwall.cloud/" + endpoint + L"?key=" + apiKey;
```

**To:**
```cpp
return L"http://localhost:8080/" + endpoint + L"?key=" + apiKey;
```

### Step 2: Configure Using Script

Run the configuration script with the `-useMockServer` flag:

```powershell
# As Administrator
.\configure-local-build.ps1 `
    -serial "TEST-SERIAL-12345" `
    -organisation "test-org-123" `
    -useMockServer `
    -mockApiKey "test-api-key-12345" `
    -enableDebugLogs `
    -start
```

### Step 3: Start Mock Server

In a separate terminal:

```bash
cd mock-api-server
API_KEY=test-api-key-12345 go run main.go
```

### Step 4: Test

The client service should now be running and connecting to your local mock server. Check the mock server logs to see incoming requests.

## Full Example

```powershell
# 1. Configure client for mock server
.\configure-local-build.ps1 `
    -serial "TEST-SERIAL-12345" `
    -organisation "test-org-123" `
    -useMockServer `
    -mockApiKey "my-custom-api-key" `
    -binFolder "build-release/bin" `
    -enableDebugLogs `
    -start

# 2. Start mock server (in another terminal)
cd mock-api-server
$env:API_KEY="my-custom-api-key"
go run main.go
```

## Parameters

- `-useMockServer` - Enables mock server mode (uses test API key, ignores region)
- `-mockApiKey` - Custom API key for mock server (default: "test-api-key-12345")
- `-serial` - Any test serial ID (used to generate glsHash, but ignored by mock server)
- `-organisation` - Your test organization ID
- `-enableDebugLogs` - Recommended for testing to see detailed logs
- `-start` - Automatically start the service after configuration

## Verification

1. **Check registry:**
   ```powershell
   Get-ItemProperty "HKLM:\SOFTWARE\Smoothwall\Safeguarding Client" | Select-Object ApiKey, OrgID, SerialId
   ```

2. **Check mock server is receiving requests:**
   - Look for log entries in the mock server console
   - Example: `[sendTextAndFile] Received capture from user@domain...`

3. **Check client logs:**
   - Event Viewer → Windows Logs → Application
   - Filter by "Smoothwall Safeguarding Client"

## Troubleshooting

### Client not connecting:
- Verify mock server is running: `curl http://localhost:8080/health`
- Check API key matches in registry and mock server
- Verify code modification to use localhost

### Service won't start:
- Check build artifacts exist in `binFolder`
- Run script without `-start` and start manually: `Start-Service sw-safeguarding-client-local-build`

### 401 Unauthorized:
- Ensure API key in registry matches mock server `API_KEY` environment variable
- Or disable API key requirement: `REQUIRE_API_KEY=false go run main.go`

## Switching Back to Real API

To switch back to the real API:

1. Revert the code change in `ConcentratorClient.cpp`
2. Rebuild the client
3. Run configure script without `-useMockServer`:
   ```powershell
   .\configure-local-build.ps1 -serial REAL_SERIAL -organisation REAL_ORG -region qa
   ```
