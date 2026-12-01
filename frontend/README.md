# Goulash Web

Каталог поставщиков и товаров на React, TypeScript, Effector, shadcn/ui и TanStack Table.

Подготовь PostgreSQL и запусти Go API на `127.0.0.1:8080` по [инструкции API](../api/README.md), затем из папки `frontend`:

```sh
npm ci
npm run dev
```

Vite направляет запросы `/api/*` в Go API. Для проверки модели и сборки выполни `npm test` и `npm run build`.
