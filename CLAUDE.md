# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**DanD** is a desktop study-management application for exam candidates, built with Go + Wails + Vue 3 + TypeScript. Students register, log tasks per day, and track weekly completion rates. Admins monitor all students.

### Tech Stack
- **Backend**: Go 1.25.0, Wails v2.12.0
- **Database**: SQLite via `modernc.org/sqlite` (pure Go, no CGO), stored at `~/.dand/dand.db`
- **Frontend**: Vue 3 + TypeScript + Pinia + Vue Router + Vite
- **Dates**: `date-fns` (frontend), Go stdlib (backend)

## Build and Development Commands

> **Linux (Ubuntu 24.04 / Linux Mint 22.3+)**: `webkit2gtk-4.0` 패키지가 없으므로 반드시 `-tags webkit2_41` 플래그가 필요합니다.

### Development Mode
```bash
wails dev -tags webkit2_41      # Linux (Ubuntu 24.04+)
wails dev                        # macOS / Windows
```

### Production Build
```bash
wails build -tags webkit2_41    # Linux (Ubuntu 24.04+)
wails build                      # macOS / Windows
```

### Frontend only (for TypeScript checks / preview)
```bash
cd frontend
npm run build          # vue-tsc --noEmit && vite build
npx vue-tsc --noEmit   # type check only
npm run dev            # standalone Vite dev server (no Go RPC)
```

### Go only
```bash
go build ./...
```

## Architecture

### Go↔Vue RPC (Wails)
Public methods on `*App` become callable from Vue as `window['go']['main']['App'][MethodName](...)`. All RPC calls return Promises.

`frontend/src/services/wails.ts` wraps every method with typed wrappers. Components and stores import from there, not directly from window.

### Session Management
In-memory only. `App.session *UserDTO` is set on Login/Register, cleared on Logout. App restart = logged-out state. The router guard calls `auth.init()` → `GetCurrentUser()` on every navigation to restore session.

### Data Model
```
users  (id, name, email, password_hash, role, exam_name, exam_date, created_at)
tasks  (id TEXT uuid, user_id, week_start TEXT "YYYY-MM-DD" Monday, day_index 0-6,
        subject, topic, goal, keyword, minutes, done 0/1, created_at)
```

`week_start` is always the ISO Monday of the week (from `currentWeekStart()` in `frontend/src/utils/week.ts`).

### Frontend State
- `stores/auth.ts` — logged-in user, isAdmin, login/logout/register
- `stores/tasks.ts` — tasks[], weekStart, todayIdx (setup store pattern, setup = Composition API)
- `stores/ui.ts` — aiPanelOpen
- All task mutations go through `stores/tasks.ts` which calls the Wails RPC and updates state in place

### Router Guards
`router/index.ts`: unauthenticated → `/login`; non-admin at `/admin` → `/calendar`.

## File Map

```
app.go           ← App struct + all 14 RPC methods
auth.go          ← hashPassword/checkPassword (bcrypt), seedAdmin
db.go            ← openDB (~/.dand/dand.db), migrate() (schema DDL)
models.go        ← User/Task structs + all DB helper functions
main.go          ← Wails window setup (1024×768)

frontend/src/
  services/wails.ts       ← typed RPC wrappers
  utils/week.ts           ← currentWeekStart, weekDays, dday, weekLabel (date-fns)
  types/task.ts           ← Task, TaskInput, UserDTO, UserSettings, StudentSummary, AISuggestion
  stores/auth.ts          ← auth store
  stores/tasks.ts         ← tasks store (real data, no mocks)
  stores/ui.ts            ← UI state
  router/index.ts         ← routes + navigation guards
  views/LoginView.vue
  views/RegisterView.vue
  views/SettingsView.vue
  components/shared/      ← AppTopBar, AppSideNav, AppIcon (32 icons), SubjectChip, ProgressRing
  components/calendar/    ← WeeklyCalendarV1 (day-grid), WeeklyCalendarV2 (lane), WeeklyToolbar
  components/tasks/       ← DailyTasksV1, DailyTasksV2, TaskCard
  components/ai/          ← AISidePanel (static suggestions → calls addTask RPC)
  components/dashboard/   ← DashboardV1, DashboardV2, BarChart, LineChart, StatCard
  components/admin/       ← AdminDashboard (fetches AdminGetAllStudents)
  data/mock.ts            ← AI_SUGGESTIONS + WEEK_DAYS (still used by AISidePanel/dashboard visual)
  constants/subjects.ts   ← SUBJECTS color map, getSubjectStyle()
  assets/styles/tokens.css ← CSS design tokens, .dand-* utility classes
```

## RPC Methods (app.go)

| Method | Auth | Description |
|---|---|---|
| Register(name, email, password) | — | Creates student, sets session |
| Login(email, password) | — | Sets session |
| Logout() | — | Clears session |
| GetCurrentUser() | — | Returns session or nil |
| GetTasks(weekStart) | login | Tasks for logged-in user in given week |
| AddTask(TaskInput) | login | Creates task, returns created task |
| UpdateTask(Task) | login | Full update (user_id enforced) |
| DeleteTask(id) | login | |
| ToggleTask(id) | login | Flips done, returns updated task |
| GetSettings() | login | exam_name + exam_date |
| SaveSettings(examName, examDate) | login | Updates + syncs session |
| ChangePassword(current, new) | login | bcrypt re-hash |
| AdminGetAllStudents(weekStart) | admin | StudentSummary[] with computed rates |
| AdminGetStudentTasks(userID, weekStart) | admin | |

Default admin: `admin@dand.kr` / `admin1234`
