# TASKS.md — tasks outside an epic of gradus

The open tasks that belong to no epic, each as its body, in Russian
([RUN.md](../RUN.md), "Task body").

- Never read whole: a session reads only its own task.
  `grep -n '^#### T' run/TASKS.md` lists them;
  `awk '/^#### T07\./{p=1;print;next} /^#### /{p=0} p' run/TASKS.md` gives one
  body.
- A new task outside an epic goes here as a body. Its number is the next free
  one, which `RUN.md` names under "Numbers"; raise it there in the same change.
- There is no table here, so a body opens with «Кто», «План» and, if any,
  «Зависит от», and a task is open while its body is here. A deferred one
  stays, with «Отложено (дата)»: the reason and when to return. A task
  deferred in an epic comes here when the epic is archived (`RUN.md`,
  "Epics").
- When the task is done, or the owner decides not to do it, its body leaves
  for `docs/plan/TASKS.md` (`RUN.md`, rule 6 and "Statuses").

## Tasks outside an epic

#### T101. Чат: граница между ответами тьютора и метка «Новое»

**Кто.** агент. **План.** — (решено владельцем при T95).

**Цель.** Два ответа тьютора подряд, без сообщения ученика между ними,
сливаются в один: конец ответа об уроке и начало вердикта «Проверить»
читаются как один текст. Ученик не видит и того, с какого места начинается
то, что пришло, пока он не смотрел в чат.

**Сделать.**

- Тонкая линия между двумя соседними ходами тьютора, между которыми нет
  сообщения ученика — в чате курса и в чате панели урока.
- Метка «Новое» — линия с надписью перед первым ходом тьютора, пришедшим,
  пока чат был вне глаз; в панели урока — те же ходы, что сейчас считает
  значок на вкладке «Чат».
- Доски макета, где два хода тьютора идут подряд (`Lesson.dc.html` и доски
  его состояний), — с той же линией; сверка экранов — без новых
  расхождений.
- Записи 29 и 35 — что решено.

**Как проверить.** Тесты интерфейса: линия между соседними ходами, её нет
после сообщения ученика и перед первым ходом; метка перед первым
непрочитанным; `just check` зелёный; стенд — урок, «Проверить», вердикт
отделён линией, метка «Новое» после возврата на вкладку «Чат».

**Разделы.** Записи 29 (ход тьютора), 35 (чат панели урока и его значок).

**Решено владельцем (2026-12-17), при T95.** Обе вещи: линия между
соседними ответами тьютора и отдельная метка «Новое» перед непрочитанным.
