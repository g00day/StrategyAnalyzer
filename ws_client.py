import asyncio
from datetime import datetime, timezone
import json
import time
import uuid
import websockets

API_TOKEN = "sk_7fea1b74dfc52b4cec5f2e527dad9638f51ade13cc27cd0bcea9a102277b8075"
WS_URI = "ws://localhost:8080/ws"
PING_INTERVAL_SEC = 15
RESPONSE_TIMEOUT_SEC = 5


def get_utc_now_iso() -> str:
  return datetime.now(timezone.utc).isoformat().replace("+00:00", "Z")


class StatusTestWSClient:

  def __init__(self, uri: str, token: str):
    self.uri = uri
    self.headers = {"Authorization": f"Bearer {token}"}
    self.ws = None
    self.send_lock = asyncio.Lock()
    self.pending_requests: dict[str, asyncio.Future] = {}

  async def send_request(
      self, msg_type: str, payload: dict | None = None
  ) -> dict:
    request_id = f"req-{uuid.uuid4().hex[:8]}"
    message = {
        "type": msg_type,
        "request_id": request_id,
    }
    if payload is not None:
      message["payload"] = payload

    loop = asyncio.get_running_loop()
    future = loop.create_future()
    self.pending_requests[request_id] = future

    try:
      async with self.send_lock:
        await self.ws.send(json.dumps(message))
        print(f"[{get_utc_now_iso()}] -> Отправлен {msg_type} ({request_id})")

      return await asyncio.wait_for(future, timeout=RESPONSE_TIMEOUT_SEC)
    finally:
      self.pending_requests.pop(request_id, None)

  async def _listen_loop(self):
    async for raw_message in self.ws:
      data = json.loads(raw_message)
      req_id = data.get("request_id")

      if req_id and req_id in self.pending_requests:
        fut = self.pending_requests[req_id]
        if not fut.done():
          fut.set_result(data)
      else:
        print(f"<- Входящее сообщение: {json.dumps(data)}")

  async def _ping_loop(self):
    """Отправляет PING каждые 15 секунд для обновления last_heartbeat_at и uptime_seconds."""
    while True:
      await asyncio.sleep(PING_INTERVAL_SEC)
      start_ts = time.perf_counter()
      pong = await self.send_request("PING")
      latency_ms = (time.perf_counter() - start_ts) * 1000

      if pong.get("type") != "PONG":
        raise RuntimeError(f"Неожиданный ответ на PING: {pong}")

      print(
          f"[{get_utc_now_iso()}] <- Получен PONG ({latency_ms:.2f} мс) — проверьте в БД обновлённый uptime_seconds и last_heartbeat_at!"
      )

  async def _test_scenario(self):
    """Пошаговый сценарий для визуальной проверки всех статусов в БД."""
    print(
        "\n=== ШАГ 1: Подключение установлено. Проверьте БД: status = 'online', uptime_seconds = 0 ==="
    )
    await asyncio.sleep(10)

    print("\n=== ШАГ 2: Открываем сделку (TRADE_OPEN) ===")
    open_resp = await self.send_request(
        "TRADE_OPEN", {"opened_at": get_utc_now_iso()}
    )
    if open_resp.get("type") != "TRADE_CREATED":
      print(f"Ошибка открытия сделки: {open_resp}")
      return

    trade_id = open_resp["payload"]["trade_id"]
    print(
        f"Сделка {trade_id} открыта. Ждём 25 секунд (за это время сработает плановый PING на 15-й сек)..."
    )
    await asyncio.sleep(25)

    print("\n=== ШАГ 3: Закрываем сделку (TRADE_CLOSE) ===")
    close_resp = await self.send_request(
        "TRADE_CLOSE",
        {
            "trade_id": trade_id,
            "pnl_abs": 32.50,
            "closed_at": get_utc_now_iso(),
        },
    )
    if close_resp.get("type") == "TRADE_CLOSED_ACK":
      print(f"Сделка {trade_id} закрыта.")

    print(
        "\n=== ШАГ 4: Ждём ещё 10 секунд перед отключением, затем переводим стратегию в 'offline' ==="
    )
    await asyncio.sleep(10)

  async def run_test(self):
    async with websockets.connect(
        self.uri,
        additional_headers=self.headers,
        ping_interval=None,
    ) as ws:
      self.ws = ws
      print(f"[{get_utc_now_iso()}] Подключено к {self.uri}")

      listener_task = asyncio.create_task(self._listen_loop())
      ping_task = asyncio.create_task(self._ping_loop())
      scenario_task = asyncio.create_task(self._test_scenario())

      # Ждём завершения тестового сценария (около 45 секунд)
      await scenario_task

      # Корректно останавливаем фоновые задачи и закрываем сокет
      ping_task.cancel()
      await ws.close()
      listener_task.cancel()

    print(
        f"\n[{get_utc_now_iso()}] === ШАГ 5: Соединение закрыто. Проверьте БД: status = 'offline', зафиксирован финальный uptime_seconds (~45 сек) ==="
    )


if __name__ == "__main__":
  client = StatusTestWSClient(WS_URI, API_TOKEN)
  try:
    asyncio.run(client.run_test())
  except websockets.InvalidStatus as e:
    print(f"Ошибка авторизации (HTTP {e.response.status_code}).")
  except ConnectionRefusedError:
    print("Не удалось подключиться: убедитесь, что Go-сервер запущен.")
  except KeyboardInterrupt:
    print("\nТест прерван вручную.")
