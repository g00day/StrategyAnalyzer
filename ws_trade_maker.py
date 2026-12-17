import asyncio
from datetime import datetime, timezone
import json
import random
import time
import uuid
import websockets

API_TOKEN = "sk_7fea1b74dfc52b4cec5f2e527dad9638f51ade13cc27cd0bcea9a102277b8075"
WS_URI = "ws://localhost:8080/ws"
PING_INTERVAL_SEC = 15
RESPONSE_TIMEOUT_SEC = 5


def get_utc_now_iso() -> str:
  return datetime.now(timezone.utc).isoformat().replace("+00:00", "Z")


def generate_random_pnl() -> float:
  """Генерирует случайный PnL (~60% прибыльных сделок)."""
  if random.random() < 0.60:
    return round(random.uniform(5.0, 45.0), 2)
  return round(random.uniform(-30.0, -3.0), 2)


class ContinuousTradeStreamClient:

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
    while True:
      await asyncio.sleep(PING_INTERVAL_SEC)
      start_ts = time.perf_counter()
      pong = await self.send_request("PING")
      latency_ms = (time.perf_counter() - start_ts) * 1000

      if pong.get("type") != "PONG":
        raise RuntimeError(f"Неожиданный ответ на PING: {pong}")

      print(f"[{get_utc_now_iso()}] PING -> PONG ({latency_ms:.1f} мс)")

  async def _trade_generator_loop(self):
    """Непрерывный поток открытия и мгновенного закрытия сделок."""
    trade_num = 0
    while True:
      trade_num += 1

      # 1. Открываем сделку
      open_resp = await self.send_request(
          "TRADE_OPEN", {"opened_at": get_utc_now_iso()}
      )
      if open_resp.get("type") != "TRADE_CREATED":
        print(f"[#{trade_num}] Ошибка открытия: {open_resp}")
        continue

      trade_id = open_resp["payload"]["trade_id"]

      # 2. Сразу закрываем сделку со случайным PnL
      pnl = generate_random_pnl()
      close_resp = await self.send_request(
          "TRADE_CLOSE",
          {
              "trade_id": trade_id,
              "pnl_abs": pnl,
              "closed_at": get_utc_now_iso(),
          },
      )

      if close_resp.get("type") == "TRADE_CLOSED_ACK":
        sign = "+" if pnl >= 0 else ""
        print(
            f"[{get_utc_now_iso()}] [#{trade_num}] {trade_id} | PnL: {sign}{pnl:.2f} $"
        )
      else:
        print(f"[#{trade_num}] Ошибка закрытия: {close_resp}")

      # Минимальная передача управления event loop, чтобы не блокировать PING-задачу
      await asyncio.sleep(0.05)

  async def run_forever(self):
    reconnect_delay = 1
    while True:
      try:
        async with websockets.connect(
            self.uri,
            additional_headers=self.headers,
            ping_interval=None,
        ) as ws:
          self.ws = ws
          reconnect_delay = 1
          print(f"[{get_utc_now_iso()}] Подключено к {self.uri}\n")

          tasks = [
              asyncio.create_task(self._listen_loop()),
              asyncio.create_task(self._ping_loop()),
              asyncio.create_task(self._trade_generator_loop()),
          ]

          done, pending = await asyncio.wait(
              tasks, return_when=asyncio.FIRST_EXCEPTION
          )
          for task in pending:
            task.cancel()
          for task in done:
            if task.exception():
              raise task.exception()

      except websockets.InvalidStatus as e:
        print(
            f"Ошибка авторизации (HTTP {e.response.status_code}). Проверьте API_TOKEN."
        )
        break
      except (
          websockets.ConnectionClosed,
          ConnectionRefusedError,
          asyncio.TimeoutError,
          OSError,
      ) as e:
        print(
            f"[{get_utc_now_iso()}] Связь потеряна ({e}). Реконнект через {reconnect_delay}с..."
        )
        for fut in self.pending_requests.values():
          if not fut.done():
            fut.set_exception(ConnectionError("WebSocket disconnected"))
        self.pending_requests.clear()

        await asyncio.sleep(reconnect_delay)
        reconnect_delay = min(reconnect_delay * 2, 30)


if __name__ == "__main__":
  client = ContinuousTradeStreamClient(WS_URI, API_TOKEN)
  try:
    asyncio.run(client.run_forever())
  except KeyboardInterrupt:
    print("\nНепрерывный генератор сделок остановлен.")
