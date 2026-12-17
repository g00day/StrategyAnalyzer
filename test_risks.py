import asyncio
from datetime import datetime, timezone
import json
import random
import time
import uuid
import websockets

API_TOKEN = "sk_a40553bb1cb3722ca44c9bd03e70a75e9749252fbc69eabb25c4a98e39c55275"
TRADES_WS_URI = "ws://localhost:8080/ws"
RISKS_WS_URI = "ws://localhost:8080/ws/risks"

PING_INTERVAL_SEC = 15
RESPONSE_TIMEOUT_SEC = 5


def get_utc_now_iso() -> str:
  return datetime.now(timezone.utc).isoformat().replace("+00:00", "Z")


def generate_pnl_10k() -> float:
  """Generates PnL scaled for $10,000 balance with occasional tail-risk losses to test EWMA shutdown."""
  roll = random.random()

  # 8% chance of a severe tail-risk loss (-350 to -180 $) to trigger EWMA threshold
  if roll < 0.08:
    return round(random.uniform(-350.0, -180.0), 2)

  # 42% chance of a regular stop-loss (-55 to -15 $)
  if roll < 0.50:
    return round(random.uniform(-55.0, -15.0), 2)

  # 50% chance of a take-profit (+20 to +75 $)
  return round(random.uniform(20.0, 75.0), 2)


class DualSocketTradingBot:

  def __init__(self, trades_uri: str, risks_uri: str, token: str):
    self.trades_uri = trades_uri
    self.risks_uri = risks_uri
    self.headers = {"Authorization": f"Bearer {token}"}

    self.trades_ws = None
    self.risks_ws = None
    self.send_lock = asyncio.Lock()
    self.pending_requests: dict[str, asyncio.Future] = {}

    # Event flag triggered upon receiving SHUTDOWN from /ws/risks
    self.shutdown_event = asyncio.Event()

  async def send_trade_request(
      self, msg_type: str, payload: dict | None = None
  ) -> dict:
    request_id = f"req-{uuid.uuid4().hex[:8]}"
    message = {"type": msg_type, "request_id": request_id}
    if payload is not None:
      message["payload"] = payload

    loop = asyncio.get_running_loop()
    future = loop.create_future()
    self.pending_requests[request_id] = future

    try:
      async with self.send_lock:
        await self.trades_ws.send(json.dumps(message))
      return await asyncio.wait_for(future, timeout=RESPONSE_TIMEOUT_SEC)
    finally:
      self.pending_requests.pop(request_id, None)

  async def _listen_trades_loop(self):
    """Reads responses from the primary /ws trading socket."""
    async for raw_message in self.trades_ws:
      data = json.loads(raw_message)
      req_id = data.get("request_id")
      if req_id and req_id in self.pending_requests:
        fut = self.pending_requests[req_id]
        if not fut.done():
          fut.set_result(data)

  async def _listen_risks_loop(self):
    """Listens to /ws/risks for RISK_ALERT events, sends RISK_ACK, and triggers emergency shutdown."""
    async for raw_message in self.risks_ws:
      data = json.loads(raw_message)
      if data.get("type") != "RISK_ALERT":
        continue

      payload = data.get("payload", {})
      action = payload.get("action")
      event_id = payload.get("event_id")
      reason = payload.get("reason", "Unknown risk breach")
      triggered_val = payload.get("triggered_value")
      limit_val = payload.get("threshold_limit")

      print(
          f"\n[{get_utc_now_iso()}] [RISK ALERT] Action: {action} | Reason: {reason} "
          f"(Loss: {triggered_val} $ > Limit: {limit_val} $)"
      )

      # Send RISK_ACK back to gateway so analyzer-backend marks acknowledged = true
      if event_id:
        ack_msg = {
            "type": "RISK_ACK",
            "request_id": f"ack-{uuid.uuid4().hex[:8]}",
            "payload": {"event_id": event_id},
        }
        await self.risks_ws.send(json.dumps(ack_msg))
        print(
            f"[{get_utc_now_iso()}] -> Sent RISK_ACK for event_id={event_id}"
        )

      if action == "SHUTDOWN":
        print(
            f"[{get_utc_now_iso()}] Emergency SHUTDOWN triggered! Halting trading loop...\n"
        )
        self.shutdown_event.set()
        return

  async def _ping_loop(self):
    """Sends heartbeat PING every 15 seconds until shutdown."""
    while not self.shutdown_event.is_set():
      await asyncio.sleep(PING_INTERVAL_SEC)
      if self.shutdown_event.is_set():
        break

      start_ts = time.perf_counter()
      pong = await self.send_trade_request("PING")
      latency_ms = (time.perf_counter() - start_ts) * 1000
      if pong.get("type") != "PONG":
        raise RuntimeError(f"Unexpected PING response: {pong}")
      print(f"[{get_utc_now_iso()}] PING -> PONG ({latency_ms:.1f} ms)")

  async def _trade_loop(self):
    """Continuously opens and closes trades until shutdown_event is set."""
    trade_num = 0
    balance = 10000.0

    while not self.shutdown_event.is_set():
      trade_num += 1
      open_resp = await self.send_trade_request(
          "TRADE_OPEN", {"opened_at": get_utc_now_iso()}
      )
      if open_resp.get("type") != "TRADE_CREATED":
        await asyncio.sleep(0.2)
        continue

      trade_id = open_resp["payload"]["trade_id"]

      # Simulated position hold time
      await asyncio.sleep(random.uniform(0.15, 0.5))

      pnl = generate_pnl_10k()
      balance += pnl

      close_resp = await self.send_trade_request(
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
            f"[#{trade_num}] PnL: {sign}{pnl:.2f} $ | Balance: {balance:.2f} $"
        )

      await asyncio.sleep(0.1)

  async def run(self):
    reconnect_delay = 1

    while not self.shutdown_event.is_set():
      try:
        async with (
            websockets.connect(
                self.trades_uri,
                additional_headers=self.headers,
                ping_interval=None,
            ) as trades_ws,
            websockets.connect(
                self.risks_uri,
                additional_headers=self.headers,
                ping_interval=None,
            ) as risks_ws,
        ):
          self.trades_ws = trades_ws
          self.risks_ws = risks_ws
          reconnect_delay = 1
          print(
              f"[{get_utc_now_iso()}] Connected to /ws and /ws/risks. Trading started...\n"
          )

          tasks = [
              asyncio.create_task(self._listen_trades_loop()),
              asyncio.create_task(self._listen_risks_loop()),
              asyncio.create_task(self._ping_loop()),
              asyncio.create_task(self._trade_loop()),
          ]

          done, pending = await asyncio.wait(
              tasks, return_when=asyncio.FIRST_COMPLETED
          )

          for task in pending:
            task.cancel()

          # If shutdown was triggered intentionally, exit cleanly without reconnecting
          if self.shutdown_event.is_set():
            print("Bot stopped gracefully due to RISK_ALERT SHUTDOWN.")
            return

          for task in done:
            if task.exception():
              raise task.exception()

      except websockets.InvalidStatus as e:
        print(
            f"Authorization failed (HTTP {e.response.status_code}). Check API_TOKEN."
        )
        return
      except Exception as e:
        if self.shutdown_event.is_set():
          return
        print(
            f"Connection lost ({e}). Reconnecting in {reconnect_delay}s..."
        )
        for fut in self.pending_requests.values():
          if not fut.done():
            fut.set_exception(ConnectionError("Disconnected"))
        self.pending_requests.clear()
        await asyncio.sleep(reconnect_delay)
        reconnect_delay = min(reconnect_delay * 2, 30)


if __name__ == "__main__":
  bot = DualSocketTradingBot(TRADES_WS_URI, RISKS_WS_URI, API_TOKEN)
  try:
    asyncio.run(bot.run())
  except KeyboardInterrupt:
    print("\nBot stopped manually.")
