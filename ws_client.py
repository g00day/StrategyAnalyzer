import asyncio
from datetime import datetime, timezone
import json
import websockets

API_TOKEN = "TestToken1111"


def get_utc_now_iso() -> str:
  """Возвращает текущее UTC-время в формате RFC 3339 (2026-12-10T00:55:00Z)."""
  return datetime.now(timezone.utc).isoformat().replace("+00:00", "Z")


async def test_trade_lifecycle():
  uri = "ws://localhost:8080/ws"
  headers = {"Authorization": f"Bearer {API_TOKEN}"}

  async with websockets.connect(uri, additional_headers=headers) as websocket:
    print(f"Подключено к {uri}\n")

    # 1. Проверка связи (ping -> pong)
    await websocket.send("ping")
    print(f"-> ping | <- {await websocket.recv()}\n")

    # 2. Открытие сделки (TRADE_OPEN)
    open_req = {
        "type": "TRADE_OPEN",
        "request_id": "req-101",
        "payload": {"opened_at": get_utc_now_iso()},
    }
    await websocket.send(json.dumps(open_req))
    print(f"-> Отправлен TRADE_OPEN:\n{json.dumps(open_req, indent=2)}\n")

    # Получаем TRADE_CREATED и извлекаем присвоенный сервером trade_id
    open_resp_raw = await websocket.recv()
    open_resp = json.loads(open_resp_raw)
    print(f"<- Получен ответ:\n{json.dumps(open_resp, indent=2)}\n")

    if open_resp.get("type") != "TRADE_CREATED":
      print("Ошибка: сделка не была создана, закрытие отменено.")
      return

    trade_id = open_resp["payload"]["trade_id"]

    # 3. Моментальное закрытие этой же сделки (TRADE_CLOSE)
    close_req = {
        "type": "TRADE_CLOSE",
        "request_id": "req-102",
        "payload": {
            "trade_id": trade_id,
            "pnl_abs": 14.85,
            "closed_at": get_utc_now_iso(),
        },
    }
    await websocket.send(json.dumps(close_req))
    print(f"-> Отправлен TRADE_CLOSE:\n{json.dumps(close_req, indent=2)}\n")

    # Получаем подтверждение закрытия TRADE_CLOSED_ACK
    close_resp_raw = await websocket.recv()
    close_resp = json.loads(close_resp_raw)
    print(f"<- Получен ответ:\n{json.dumps(close_resp, indent=2)}")


if __name__ == "__main__":
  try:
    asyncio.run(test_trade_lifecycle())
  except websockets.InvalidStatus as e:
    print(f"Ошибка авторизации (HTTP {e.response.status_code}).")
  except ConnectionRefusedError:
    print("Не удалось подключиться: убедитесь, что Go-сервер запущен.")
