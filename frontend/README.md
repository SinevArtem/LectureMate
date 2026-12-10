# LectureMate Frontend

React 19 + TypeScript + Vite + Tailwind CSS 4 + tldraw + KaTeX.

```sh
npm ci
npm run dev     # сервер разработки Vite (http://localhost:5173)
npm run build   # проверка типов и production-сборка в dist/
npm run lint    # oxlint
```

Основные папки в `src/`:

- `pages/` — дашборд, решение задачи, библиотека, профиль, друзья;
- `components/board/` — доска tldraw;
- `components/solve/` — условие задачи, рисунки и графики;
- `components/ai-panel/` — панель помощника по решению;
- `data/tasks.ts` — типы задач и подписи разделов и тем ОГЭ;
- `hooks/` — распознавание доски, друзья, сессия тренировки.
