# How to Connect the Client to Mock API Server

The client constructs API URLs using the format:
```
https://{glsHash}-mms.smoothwall.cloud/{endpoint}?key={apiKey}
```

Where `glsHash` is derived from the `SerialId` in the registry.

## Option 1: Modify Windows Hosts File (Easiest - No Code Changes)

This method redirects all `*.smoothwall.cloud` domains to your local mock server.

### Steps:

1. **Find your glsHash:**
   - Check the client logs or Event Viewer for the API URLs
   - The glsHash is the part before `-mms.smoothwall.cloud`
   - Example: If URL is `https://abc123-mms.smoothwall.cloud/...`, then glsHash is `abc123`

2. **Edit hosts file:**
   - Open Notepad as Administrator
   - Open file: `C:\Windows\System32\drivers\etc\hosts`
   - Add this line (replace `abc123` with your actual glsHash):
   ```
   127.0.0.1    abc123-mms.smoothwall.cloud
   ```
   - Or to redirect ALL smoothwall.cloud subdomains (if you have multiple):
   ```
   127.0.0.1    mms.smoothwall.cloud
   *.mms.smoothwall.cloud
   ```

3. **Start the mock server:**
   ```bash
   cd mock-api-server
   go run main.go
   ```

4. **Configure the mock server to accept any glsHash:**
   - The mock server doesn't validate the glsHash, so it will work with any value
   - Make sure the API key matches what's in the registry

### Limitations:
- HTTPS will fail because the certificate won't match localhost
- You'll need to modify the client code to disable SSL certificate validation OR use HTTP

## Option 2: Modify Code to Use Localhost (Recommended for Development)

Modify the `makeApiUrl` function to use localhost instead of the cloud domain.

### Steps:

1. **Edit `sw-safeguarding-client-common/ConcentratorClient.cpp`:**

   Find the `makeApiUrl` function (around line 28-32) and modify it:

   ```cpp
   std::wstring makeApiUrl(const std::wstring & glsHash, const std::wstring & endpoint,
       const std::wstring & apiKey)
   {
       // For local testing - use HTTP instead of HTTPS
       return L"http://localhost:8080/" + endpoint + L"?key=" + apiKey;
       
       // Original code (commented out):
       // return L"https://" + glsHash + L"-mms.smoothwall.cloud/" + endpoint + L"?key=" + apiKey;
   }
   ```

2. **Disable SSL certificate validation (if needed):**
   - The client already has code to handle invalid certificates
   - Check `WinHttpClient.cpp` - it may already skip certificate validation in debug mode

3. **Rebuild the client**

4. **Start the mock server:**
   ```bash
   cd mock-api-server
   PORT=8080 go run main.go
   ```

## Option 3: Use Environment Variable for Base URL (Best for Flexibility)

Add a registry setting or environment variable to configure the base URL.

### Steps:

1. **Add registry value for API Base URL:**
   - Add a new registry value: `HKEY_LOCAL_MACHINE\SOFTWARE\Smoothwall\Safeguarding Client\ApiBaseUrl`
   - Set it to: `http://localhost:8080` (or your mock server URL)

2. **Modify `ConcentratorClient.cpp`:**

   Add to `SWSettings.h`:
   ```cpp
   std::wstring GetApiBaseUrl();
   ```

   Add to `SWSettings.cpp`:
   ```cpp
   std::wstring CSWSettings::GetApiBaseUrl()
   {
       return m_szApiBaseUrl.empty() ? L"" : m_szApiBaseUrl;
   }
   ```

   Modify `makeApiUrl`:
   ```cpp
   std::wstring makeApiUrl(const std::wstring & glsHash, const std::wstring & endpoint,
       const std::wstring & apiKey)
   {
       auto & settings{ *CSWSettings::GetSettings() };
       std::wstring baseUrl = settings.GetApiBaseUrl();
       
       if (!baseUrl.empty()) {
           // Use custom base URL from registry
           return baseUrl + L"/" + endpoint + L"?key=" + apiKey;
       }
       
       // Default: use GLS-based URL
       return L"https://" + glsHash + L"-mms.smoothwall.cloud/" + endpoint + L"?key=" + apiKey;
   }
   ```

3. **Set registry value:**
   ```powershell
   # Run as Administrator
   Set-ItemProperty -Path "HKLM:\SOFTWARE\Smoothwall\Safeguarding Client" -Name "ApiBaseUrl" -Value "http://localhost:8080" -Type String
   ```

## Option 4: Use a Proxy Server

Use a proxy like Fiddler or mitmproxy to intercept and redirect requests.

### Steps:

1. **Install a proxy tool** (Fiddler, mitmproxy, Charles Proxy)

2. **Configure proxy in registry:**
   - Set `ProxyServer` in registry to point to your proxy
   - Example: `127.0.0.1:8888`

3. **Configure proxy to redirect:**
   - Set up rules to redirect `*.smoothwall.cloud` requests to `localhost:8080`

## Recommended Setup for Testing

For easiest testing, use **Option 2** (modify code) with these settings:

1. **Modify `makeApiUrl` to use localhost:**
   ```cpp
   return L"http://localhost:8080/" + endpoint + L"?key=" + apiKey;
   ```

2. **Ensure mock server uses matching API key:**
   ```bash
   # Get API key from registry
   # Then start mock server with that key
   API_KEY=your-registry-api-key go run main.go
   ```

3. **Registry settings needed:**
   - `SerialId`: Any valid serial (used to generate glsHash, but ignored by mock server)
   - `OrgID`: Your test organization ID
   - `ApiKey`: Must match the `API_KEY` environment variable in mock server

4. **Test the connection:**
   - Start the mock server
   - Trigger a capture in the client
   - Check mock server logs to see incoming requests

## Troubleshooting

### Client not connecting:
- Check that mock server is running: `curl http://localhost:8080/health`
- Verify API key matches in both client registry and mock server
- Check Windows Firewall isn't blocking port 8080
- Check client logs/Event Viewer for connection errors

### SSL Certificate errors:
- Use HTTP (`http://`) instead of HTTPS (`https://`) for local testing
- Or disable SSL validation in the client code

### 401 Unauthorized:
- Verify the API key in registry matches the `API_KEY` environment variable
- Or set `REQUIRE_API_KEY=false` in mock server for testing

### Connection refused:
- Ensure mock server is running on the correct port
- Check if another service is using port 8080
- Try a different port: `PORT=9090 go run main.go`

## Quick Test Script

Create a PowerShell script to set up the test environment:

```powershell
# setup-test.ps1
# Run as Administrator

$regPath = "HKLM:\SOFTWARE\Smoothwall\Safeguarding Client"

# Set test values (adjust as needed)
Set-ItemProperty -Path $regPath -Name "ApiKey" -Value "test-api-key-12345" -Type String
Set-ItemProperty -Path $regPath -Name "OrgID" -Value "test-org-123" -Type String
Set-ItemProperty -Path $regPath -Name "SerialId" -Value "TEST-SERIAL-12345" -Type String

Write-Host "Registry configured. Start mock server with:"
Write-Host "API_KEY=test-api-key-12345 go run main.go"
```
