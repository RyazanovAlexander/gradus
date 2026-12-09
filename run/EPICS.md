# EPICS.md — epics for later of gradus

The epics that are not taken yet ([RUN.md](../RUN.md), "Epics").

- A row has a result and a basis, no tasks yet. The order of the rows is the
  order the epics are taken in, until the owner decides otherwise.
- Read when the next epic is chosen and planned, not by each task. Once an
  epic is split into tasks, they go to `RUN.md` and its row leaves.
- Numbers are not reused: next — E7.

## Epics for later

| ID | Epic | Result | Basis |
|---|---|---|---|
| E5 | Финиш курса: скорость или доказательство | Курс доходит до финиша — подтверждённой цели. Решено, может ли курс закончиться с узлами «со слов» и «проверено на глаз» (запись 22, Deferred), что делает тьютор, когда ученик говорит «я это знаю», что ученик видит на финише и что с курсом после него. Владелец доходит до финиша на своём курсе. | DECISIONS.md: записи 22, 32; DESIGN.md: «Core loop»; README макета: «The course's page», «The states of a node», «What is open» 2; E4 — до финиша нужно дойти |
| E6 | IDE в браузере | Ученик выбирает IDE, видит её в браузере, в интерфейсе gradus, и пишет код урока в ней. Пересматривает запись 31 — «The lesson's page holds no IDE and no editor of its own» — и отвергнутый там контейнер набора с IDE в браузере; что изменилось — решение владельца (2026-12-09) работать в IDE в браузере. Первая задача — решение записью DECISIONS.md: какие IDE на выбор; где работает её сервер — машина ученика или контейнер; граница исполнения для её терминала и задач (запись 31); учётные данные движков; лицензии, расширение Go вне Marketplace, новая зависимость (AGENTS.md: «Ask before adding a dependency»). | DECISIONS.md: записи 9, 10, 24, 25, 31; README макета: «A lesson» (`Course.dc.html`), «What is open» 9, 10; AGENTS.md: «Keep the execution boundary», «Never handle the learner's credentials»; E5 |
