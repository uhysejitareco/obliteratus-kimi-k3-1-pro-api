const apiKey = process.env.NANOGPT_API_KEY;
if (!apiKey) throw new Error("Set NANOGPT_API_KEY first.");

const response = await fetch("https://api.nano-gpt.com/api/v1/chat/completions", {
  method: "POST",
  headers: {
    Authorization: "Bearer " + apiKey,
    "Content-Type": "application/json",
  },
  body: JSON.stringify({
    model: "obliteratus/kimi-k3.1-pro-obliterated",
    messages: [
      { role: "user", content: "List two benefits of API request timeouts." },
    ],
  }),
  signal: AbortSignal.timeout(60_000),
});

if (!response.ok) {
  throw new Error("HTTP " + response.status + ": " + (await response.text()));
}

const result = await response.json();
console.log(result.choices[0].message.content);
