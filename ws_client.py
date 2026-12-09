import asyncio
from datetime import datetime, timezone
import json
import websockets

API_TOKEN = "TestToken1111"


async def run_client():
  uri = "ws://localhost:8080/ws"
  headers = {"Authorization": f"Bearer {API_TOKEN}"}

  async with websockets.connect(uri, additional_headers=headers) as websocket:
    print(f"Подключено к {uri}\n")

    # 1. Отправка ping
    await websocket.send("ping")
    print("-> Отправлено: ping")
    print(f"<- Получено: {await websocket.recv()}\n")

    # 2. Отправка JSON TRADE_OPEN
    trade_open_msg = {
        "type": "TRADE_OPEN",
        "request_id": "req-101",
        "payload": {
            "opened_at": (
                datetime.now(timezone.utc)
                .isoformat()
                .replace("+00:00", "Z")
            )
        },
    }

    await websocket.send(json.dumps(trade_open_msg))
    print(f"-> Отправлено JSON:\n{json.dumps(trade_open_msg, indent=2)}\n")

    raw_response = await websocket.recv()
    parsed_response = json.loads(raw_response)
    print(f"<- Получено JSON:\n{json.dumps(parsed_response, indent=2)}")


if __name__ == "__main__":
  asyncio.run(run_client())
