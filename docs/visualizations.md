# Пошаговые локальные визуализации

Открыть [visualizations.html](visualizations.html) обычным браузером. Сеть, Node и сервер не требуются. Шесть сцен: Push, Pop, Heap Sort, поиск BST, Graph BFS и Graph DFS. Выбор сцены, следующий/предыдущий шаг, ползунок и autoplay с паузой.

Сначала предскажите следующий индекс/узел, затем выполните шаг, объясните инвариант и откройте Go. Карта слайдов и пауз — в [сценарии](live-coding-script.md). Данные — [visualizations-data.json](visualizations-data.json); исходник фиксированных сцен internal/demo/scenes.go. Это снимки одного примера, не параллельная реализация алгоритмов. Финальные состояния сопоставлены с настоящим API в scenes_test.go.

Пересобрать из корня:

```sh
go run ./cmd/06_visualizations > docs/visualizations-data.json
go run ./cmd/06_visualizations -html > docs/visualizations.html
go test ./internal/demo
```

На Heap Sort зелёным обозначен уже готовый хвост. В DFS список Frontier в JSON обозначает стек вызовов, в BFS — FIFO. Назад возвращает прошлый снимок, не запускает обратный алгоритм.

Дополнительно: [Algo Lab](https://byte-sized-algorithms.vercel.app/), [ссылка на KMP из прошлого урока](https://byte-sized-algorithms.vercel.app/#/kmp/1). Нужную структуру выбирайте в меню. KMP не является обязательной темой урока 9. Локальные сцены не зависят от доступности сайта; новых MP4 в этом проекте нет.
