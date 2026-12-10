import asyncio
from datetime import datetime, timezone
import json
import websockets

API_TOKEN = "TestToken1111"


def get_utc_now_iso() -> str:
  """Возвращает текущее UTC-время в формате RFC 3339 (2026-12-10T00:55:00Z)."""
  return datetime.now(timezone.utc).isoformat().replace("+00:00", "Z")


async def send_and_receive(websocket, message: dict) -> dict:
  """Отправляет JSON-сообщение, выводит его в лог и возвращает распарсенный ответ."""
  await websocket.send(json.dumps(message))
  print(f"-> Отправлен {message['type']}:\n{json.dumps(message, indent=2)}\n")

  raw_response = await websocket.recv()
  parsed_response = json.loads(raw_response)
  print(
      f"<- Получен {parsed_response.get('type')}:\n{json.dumps(parsed_response, indent=2)}\n"
  )
  return parsed_response


async def test_trade_lifecycle():
  uri = "ws://localhost:8080/ws"
  headers = {"Authorization": f"Bearer {API_TOKEN}"}

  async with websockets.connect(uri, additional_headers=headers) as websocket:
    print(f"Подключено к {uri}\n")

    # 1. Проверка связи в едином JSON-формате (PING -> PONG)
    ping_req = {
        "type": "PING",
        "request_id": "req-100",
    }
    pong_resp = await send_and_receive(websocket, ping_req)
    if pong_resp.get("type") != "PONG":
      print("Ошибка: ожидался PONG от сервера.")
      return

    # 2. Открытие сделки (TRADE_OPEN)
    open_req = {
        "type": "TRADE_OPEN",
        "request_id": "req-101",
        "payload": {"opened_at": get_utc_now_iso()},
    }
    open_resp = await send_and_receive(websocket, open_req)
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
    close_resp = await send_and_receive(websocket, close_req)
    if close_resp.get("type") == "TRADE_CLOSED_ACK":
      print(f"Цикл сделки {trade_id} успешно завершён.")


if __name__ == "__main__":
  try:
    asyncio.run(test_trade_lifecycle())
  except websockets.InvalidStatus as e:
    print(f"Ошибка авторизации (HTTP {e.response.status_code}).")
  except ConnectionRefusedError:
    print("Не удалось подключиться: убедитесь, что Go-сервер запущен.")
