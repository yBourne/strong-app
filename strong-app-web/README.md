# strong-app-web

Vite + React + TypeScript frontend for Strong App.

## Implemented

- auth flow with protected routes
- template list/detail/create/edit/delete
- shared template editor with duplicate/remove/reorder
- exercise library create/archive UX
- active workout flow with rest timer persistence
- history list/detail views

## Local Dev

1. Install dependencies:

   ```bash
   npm install
   ```

2. Start the app:

   ```bash
   npm run dev -- --host 127.0.0.1
   ```

3. Open:

   - `http://127.0.0.1:5173`

## Environment

- `VITE_API_BASE_URL`
  - default: `http://localhost:8080/api`
  - recommended for `127.0.0.1` local runs:

    ```bash
    VITE_API_BASE_URL=http://127.0.0.1:8080/api npm run dev -- --host 127.0.0.1
    ```

## Verification

```bash
npm test
npm run build
```
