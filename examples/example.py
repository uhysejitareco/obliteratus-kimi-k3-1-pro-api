import json
import os
from urllib.error import HTTPError
from urllib.request import Request, urlopen

api_key = os.environ.get("NANOGPT_API_KEY")
if not api_key:
    raise SystemExit("Set NANOGPT_API_KEY first.")

payload = {
    "model": "obliteratus/kimi-k3.1-pro-obliterated",
    "messages": [
        {"role": "user", "content": "List two benefits of API request timeouts."}
    ],
}

request = Request(
    "https://api.nano-gpt.com/api/v1/chat/completions",
    data=json.dumps(payload).encode("utf-8"),
    headers={
        "Authorization": f"Bearer {api_key}",
        "Content-Type": "application/json",
    },
    method="POST",
)

try:
    with urlopen(request, timeout=60) as response:
        result = json.load(response)
except HTTPError as error:
    body = error.read().decode("utf-8", errors="replace")
    raise SystemExit(f"HTTP {error.code}: {body}") from None

print(result["choices"][0]["message"]["content"])
