# Hadezbox

Diário de filmes com contas de usuário, dados do TMDB e PostgreSQL.

## Configuração

Copie `backend/.env.example` para `backend/.env` e preencha:

- `TMDB_READ_ACCESS_TOKEN`: o "Token de Leitura da API" do TMDB (o longo, que começa com `eyJ`).
- `DATABASE_URL`: a URL do PostgreSQL. Serve o Neon ou um Postgres local.

## Como rodar

São três passos. Os dois últimos ficam em terminais separados.

**1. Banco local** (pule se usar o Neon). Precisa ser ligado de novo depois de reiniciar o computador:

```powershell
& "$env:USERPROFILE\sdk\pgsql\bin\pg_ctl.exe" -D "$env:USERPROFILE\sdk\pgsql-data" -l "$env:USERPROFILE\sdk\pgsql-data\server.log" start
```

Para desligar, troque `start` por `stop`.

**2. Backend (Go)**: as tabelas são criadas sozinhas na primeira execução.

```powershell
cd backend
go run .
```

Sobe em http://localhost:8080.

**3. Frontend (React + Vite)**

```powershell
cd frontend
npm install   # só na primeira vez
npm run dev
```

Abra http://localhost:5180. O Vite repassa as chamadas `/api` para o backend.
