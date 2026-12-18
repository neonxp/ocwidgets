# Виджеты ocwidgets: справочник агента

Виджет — фрагмент HTML без обёрток `<html>`/`<head>`/`<body>`, инлайновые `<script>` и `<style>`.
Внешние URL запрещены политикой песочницы (ничего не грузится из сети).

## Данные
Окно виджета получает `window.__WIDGET_DATA__` — JSON из аргумента `data` инструмента.
Читай его один раз при инициализации: `const d = window.__WIDGET_DATA__ || {}`.

## Alpine.js (уже подключён, если в HTML есть x-data)
- x-data="myWidget()" + регистрация компонента:

  document.addEventListener('alpine:init',()=>{
    Alpine.data('myWidget',()=>({ count:0, items:[] }))
  })

- Шаблон:

  <div x-data="myWidget">
    <span x-text="count"></span>
    <button @click="count++">+1</button>
    <template x-for="x in items" :key="x.id"><p x-text="x.name"></p></template>
    <p x-show="err" x-text="err"></p>
  </div>

- Частые директивы: `x-show`, `x-text`, `x-html` (только доверенный), `x-model` (поля ввода),
  `@click`/`x-on:click`, `x-bind:class`, `x-ref` + `$refs`, `x-if`, `x-transition`.
- `Alpine.store('имя', {...})` — общее состояние между компонентами виджета.
- Alpine не перерисовывает виджет целиком — это декларативный слой, не SPA-фреймворк.

## Мост к MCP-серверу
- `await window.ocwidgets.callTool('имя_инструмента', {аргументы})` — проксирует tools/call
  на сервер ocwidgets (только его инструменты) и возвращает CallToolResult.
- `window.ocwidgets.openLink(url)` — открыть ссылку в браузере пользователя.

## Оформление
Подключены классы: `oc-muted`, `oc-good`, `oc-bad`, `oc-warn`, `oc-info`, `oc-grid` (сетка карточек),
карточки `article.card` (с `header`/`footer`), таблицы `table.striped`, кнопки `button` (`.secondary`).
Тема: у `<html>` стоит `data-theme="light|dark"`, доступны CSS-переменные `--dc-tx-1` (текст),
`--dc-bg-1` (фон), `--dc-bg-3` (рамка), `--oc-muted`, `--oc-good`, `--oc-bad`, `--oc-accent`.
Виджет живёт в узкой колонке чата (ширина ~320–800px), высота подстраивается сама
(ResizeObserver); вертикальных версток на 100vh избегай.

## Ограничения
- Никаких fetch/XHR/WebSocket к внешним адресам — песочница отклонит.
- Никаких вложенных iframe; на localStorage/cookie полагаться нельзя (origin меняется).
- Никаких top-level await в `<script>`; обработчики инициализации вешай на `alpine:init`.
- Кнопка без серверного действия — просто JS внутри виджета, это нормально.
