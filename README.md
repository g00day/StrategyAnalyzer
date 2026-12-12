# Frontend VUEJS 

## Сборка docker образа

`docker build -f Dockerfile.frontend -t frontend-image-strategy-analyzer .`
команда для сборки образа с тегом _frontend-image-strategy-analyzer_

## Подключение к стеку Docker Swarm

Нужно добавить _frontend_ в раздел _services_:
```
services: 
  #другие сервисы
  frontend:
    image: frontend-image-strategy-analyzer
    ports:
      - "8000:80"
```

## Локальный запуск для разработки

```
npm ci
npm run dev
```

фронтенд будет доступен по адресу: [_127.0.0.1:5173_](http://localhost:5173)