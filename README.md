# Green API Proxy

A minimal HTTP proxy for selected Green API methods. It uses the official Green API Go SDK, provides basic input validation and simple mocks for tests, and returns Green API responses (status codes and bodies) as-is without modification. A Dockerfile is included for easy deployment.

Supported Green API methods

- Account.getSettings
- Account.getStateInstance
- Sending.sendMessage
- Sending.sendFileByUrl

Key behavior

- Input validation:
  - Credentials: idInstance and apiTokenInstance are required.
  - Phone: must be in E.164 format.
  - Message: non-empty, up to 4096 characters.
  - URL: must be a valid http(s) link and look like a direct file URL.
- Response forwarding:
  - The server forwards the SDK’s APIResponse (status_code, status_message, body, timestamp) to the client without altering the payload semantics and displays its body in a read-only window.
  - If the upstream returns non‑JSON content (e.g., an HTML error page), it is safely returned as a string to ensure the overall response remains valid JSON.
  - If the SDK provides no response (only an error), a simple error envelope is returned.

Frontend

- A small static UI (htmx) is included to send requests and display only the “body” from the APIResponse.
- Success/error notification is based on the upstream status_code when present.

Run locally

- go run ./...
- Open http://localhost:8080

Docker

- docker build -t greenapi-proxy .
- docker run --rm -p 8080:8080 -e PORT=8080 greenapi-proxy

Testing

- go test ./...
- Tests use a simple MockClient that returns canned APIResponse payloads.
