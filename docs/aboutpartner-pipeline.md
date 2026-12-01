# Обработка карточек «О Партнёре»

Сервис `scraper` в Docker Compose запускает два независимых цикла.

- Три HTTP-воркера читают первую страницу каталога Владимира, сверяют ИНН производителя с `ingestion.vladimir_companies` и сохраняют текст товарных страниц в `ingestion.aboutpartner_cards`. Повторный сбор того же текста для того же ИНН и URL не создаёт дубликат.
- Обработчик опрашивает PostgreSQL каждые 30 секунд и отправляет ещё не обработанные тексты в Ollama. Подтверждённые цитатами поля записываются в `ingestion.aboutpartner_extractions`. Отсутствующие данные остаются JSON null. Ошибка Ollama оставляет карточку доступной для следующей попытки.

Compose задаёт `OLLAMA_URL=http://host.docker.internal:11434` и `OLLAMA_MODEL=qwen3.5:2b-q4_K_M` по умолчанию. Сбор повторяется через `SCRAPER_INTERVAL` (24 часа по умолчанию). Чтобы запустить новую сборку, используйте `docker compose up -d --build scraper`. Журнал доступен через `docker compose logs -f scraper`.

Для проверки заполнения таблиц:

```sh
docker compose exec -T db psql -U goulash -d goulash -c '
SELECT (SELECT count(*) FROM ingestion.aboutpartner_cards) AS cards,
       (SELECT count(*) FROM ingestion.aboutpartner_extractions) AS extractions;'
```

Результат модели остаётся в отдельной таблице для проверки перед публикацией в каталог приложения.

## Прогресс

Страница `/parsing` опрашивает `GET /api/parsing/progress` каждые пять секунд. Сбор считается по сохранённым версиям карточек, обработка — по результатам для модели из `OLLAMA_MODEL`. В ожидающие входят версии без результата, включая карточки, которые будут обработаны повторно после ошибки.
