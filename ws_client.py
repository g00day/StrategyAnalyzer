import asyncio
from datetime import datetime, timezone
import json
import websockets

API_TOKEN = "sk_7fea1b74dfc52b4cec5f2e527dad9638f51ade13cc27cd0bcea9a102277b8075"
WS_URI = "ws://localhost:8080/ws"


def get_utc_now_iso() -> str:
  """Возвращает текущее UTC-время в формате RFC 3339."""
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
  headers = {"Authorization": f"Bearer {API_TOKEN}"}

  async with websockets.connect(WS_URI, additional_headers=headers) as websocket:
    print(f"Подключено к {WS_URI}\n")

    # 1. Проверка связи (PING -> PONG)
    ping_req = {
        "type": "PING",
        "request_id": "req-100",
    }
    pong_resp = await send_and_receive(websocket, ping_req)
    if pong_resp.get("type") != "PONG":
      print("Ошибка: ожидался PONG от сервера.")
      return

    # 2. Открытие сделки (TRADE_OPEN -> TRADE_CREATED)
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

    # Небольшая пауза, имитирующая реальную торговлю и дающая воркеру зафиксировать открытие в БД
    await asyncio.sleep(0.5)

    # 3. Закрытие этой же сделки (TRADE_CLOSE -> TRADE_CLOSED_ACK)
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
    else:
      print(f"Ошибка при закрытии сделки: {close_resp}")


if __name__ == "__main__":
  try:
    asyncio.run(test_trade_lifecycle())
  except websockets.InvalidStatus as e:
    print(
        f"Ошибка авторизации (HTTP {e.response.status_code}). Проверьте API_TOKEN и работу analyzer-backend."
    )
  except ConnectionRefusedError:
    print(
        "Не удалось подключиться: убедитесь, что websocket-gateway запущен на порту 8080."
    )
