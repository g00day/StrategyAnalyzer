import asyncio
from datetime import datetime
import json
import websockets

API_TOKEN = "TestToken1111"
RISKS_URI = "ws://localhost:8080/ws/risks"


def handle_shutdown(payload: dict) -> None:
  """Обработчик команды экстренной остановки (SHUTDOWN)."""
  event_id = payload.get("event_id")
  metric = payload.get("metric_type")
  triggered = payload.get("triggered_value")
  threshold = payload.get("threshold_value")

  print(
      "\n[CRITICAL] Получен сигнал SHUTDOWN!\n"
      f"  Event ID : {event_id}\n"
      f"  Метрика  : {metric}\n"
      f"  Значение : {triggered} (порог: {threshold})\n"
      "  Действие : Экстренная остановка торгового бота...\n"
  )


async def listen_risks() -> None:
  headers = {"Authorization": f"Bearer {API_TOKEN}"}

  while True:
    try:
      async with websockets.connect(
          RISKS_URI, additional_headers=headers
      ) as websocket:
        now = datetime.now().strftime("%H:%M:%S")
        print(
            f"[{now}] Подключено к {RISKS_URI}. Ожидание событий риска..."
        )

        # Читаем входящий поток сообщений по мере их поступления от сервера
        async for raw_message in websocket:
          now = datetime.now().strftime("%H:%M:%S")
          data = json.loads(raw_message)
          msg_type = data.get("type")

          print(f"[{now}] <- Получено сообщение ({msg_type}):")
          print(json.dumps(data, indent=2))

          if msg_type == "SHUTDOWN":
            handle_shutdown(data.get("payload", {}))

    except websockets.InvalidStatus as e:
      print(
          f"Ошибка авторизации (HTTP {e.response.status_code}). Проверьте"
          " токен."
      )
      break
    except websockets.ConnectionClosed as e:
      print(
          f"Соединение с /ws/risks закрыто (код {e.code}). Переподключение"
          " через 5 сек..."
      )
      await asyncio.sleep(5)
    except ConnectionRefusedError:
      print("Сервер недоступен. Повторная попытка через 5 сек...")
      await asyncio.sleep(5)


if __name__ == "__main__":
  try:
    asyncio.run(listen_risks())
  except KeyboardInterrupt:
    print("\nКлиент рисков остановлен пользователем.")
