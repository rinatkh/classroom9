# CI: локальная проверка и GitHub Actions

[Workflow](../.github/workflows/ci.yml) запускается на push, pull_request и workflow_dispatch. Использует Go 1.22.12, ubuntu-24.04, только чтение contents. Отдельного деплоя/CD нет: в этом уроке исполняемые учебные примеры, а не сервис для выкладки.

Локальный эквивалент — `make ci`: fmt-check, vet, все tests, race, coverage, сборка cmd и bench-smoke. `make test-integration` проверяет фактический вывод двенадцати запусков/сценариев команд. Coverage сохраняется в coverage.out, Actions публикует его артефактом. Performance-замеры не служат порогом CI, smoke использует только 1x.

Официальные README actions/checkout, setup-go и upload-artifact на дату подготовки используют v7; это версия action, она не повышает Go toolchain урока. Новый workflow реально выполнится в GitHub после применения патча и push. Успешный локальный make ci не является утверждением об уже выполненном удалённом Actions run.

Если шаг падает, откройте первый FAIL/subtest и повторите соответствующую Make-команду локально. Не удаляйте tests и не заменяйте функциональную проверку флагом -run '^$'. В homework compile-only используется только в явно названном starter-check, а приёмка решений выполняется отдельно.
