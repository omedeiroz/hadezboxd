-- Gera o SQL que deixa os dados de uma conta no Neon iguais aos do banco local.
-- Não contém dados: só lê o banco local e escreve o script. O resultado traz e-mail,
-- hash da senha e o diário, por isso vai para sql/neon/dados/, que fica fora do git.
--
-- Uso (na raiz do repositório, com DATABASE_URL do banco local em $env:PGURL):
--   psql $env:PGURL -X -q -At -v ON_ERROR_STOP=1 -v usuario=hadez -f sql/neon/gerar-dados.sql -o sql/neon/dados/AAAA-MM-DD.sql
--
-- O script gerado espelha a conta: cria ou atualiza o usuário, grava diário, lista
-- "Quero assistir", favoritos e preferência do sorteio, e apaga no Neon o que não existe
-- mais aqui. Pode rodar mais de uma vez. Sessões não são copiadas.

\set ON_ERROR_STOP 1
SELECT set_config('hz.usuario', :'usuario', false) AS _usuario \gset

-- Para com erro (divisão por zero) se o usuário não existir no banco local.
SELECT 1 / (count(*) = 1)::int AS _existe
FROM users WHERE username = current_setting('hz.usuario') \gset

SELECT format(E'-- Dados da conta %s para o Neon, gerado em %s a partir do banco local.\n'
              '-- Rode depois de sql/neon/schema.sql. NÃO coloque este arquivo no git.\n\nBEGIN;\n',
              username, to_char(now(), 'YYYY-MM-DD HH24:MI'))
FROM users WHERE username = current_setting('hz.usuario');

-- Usuário: cria ou atualiza pelo nome de usuário.
SELECT format(E'\nINSERT INTO users (username, email, password_hash, display_name, bio, created_at, updated_at)\n'
              'VALUES (%L, %L, %L, %L, %L, %L::timestamptz, %L::timestamptz)\n'
              'ON CONFLICT (username) DO UPDATE SET email = EXCLUDED.email, password_hash = EXCLUDED.password_hash,\n'
              '  display_name = EXCLUDED.display_name, bio = EXCLUDED.bio, updated_at = EXCLUDED.updated_at;',
              username, email, password_hash, display_name, bio, created_at, updated_at)
FROM users WHERE username = current_setting('hz.usuario');

-- Diário
SELECT format(E'\n-- Diário: %s filmes\nINSERT INTO diary_entries (user_id, tmdb_id, title, original_title, release_date, year, poster_path,\n'
              '  backdrop_path, overview, director, genres, runtime, rating, liked, review, watched_at, created_at, updated_at)\n'
              'SELECT u.id, v.* FROM users u, (VALUES\n%s\n) AS v(tmdb_id, title, original_title, release_date, year, poster_path, backdrop_path,\n'
              '  overview, director, genres, runtime, rating, liked, review, watched_at, created_at, updated_at)\n'
              'WHERE u.username = %L\n'
              'ON CONFLICT (user_id, tmdb_id) DO UPDATE SET title = EXCLUDED.title, original_title = EXCLUDED.original_title,\n'
              '  release_date = EXCLUDED.release_date, year = EXCLUDED.year, poster_path = EXCLUDED.poster_path,\n'
              '  backdrop_path = EXCLUDED.backdrop_path, overview = EXCLUDED.overview, director = EXCLUDED.director,\n'
              '  genres = EXCLUDED.genres, runtime = EXCLUDED.runtime, rating = EXCLUDED.rating, liked = EXCLUDED.liked,\n'
              '  review = EXCLUDED.review, watched_at = EXCLUDED.watched_at, created_at = EXCLUDED.created_at,\n'
              '  updated_at = EXCLUDED.updated_at;',
              count(*),
              string_agg(format('  (%L::bigint, %L, %L, %L, %L::bigint, %L, %L, %L, %L, %L, %L::bigint, %L::numeric, %L::boolean, %L, %L, %L::timestamptz, %L::timestamptz)',
                                d.tmdb_id, d.title, d.original_title, d.release_date, d.year, d.poster_path, d.backdrop_path,
                                d.overview, d.director, d.genres, d.runtime, d.rating, d.liked, d.review, d.watched_at,
                                d.created_at, d.updated_at), E',\n' ORDER BY d.tmdb_id),
              current_setting('hz.usuario'))
FROM diary_entries d JOIN users u ON u.id = d.user_id
WHERE u.username = current_setting('hz.usuario')
HAVING count(*) > 0;

SELECT format(E'DELETE FROM diary_entries WHERE user_id = (SELECT id FROM users WHERE username = %L)\n'
              '  AND tmdb_id <> ALL (ARRAY[%s]::bigint[]);',
              current_setting('hz.usuario'),
              coalesce((SELECT string_agg(d.tmdb_id::text, ',' ORDER BY d.tmdb_id) FROM diary_entries d JOIN users u ON u.id = d.user_id
                        WHERE u.username = current_setting('hz.usuario')), ''));

-- Quero assistir
SELECT format(E'\n-- Quero assistir: %s filmes\nINSERT INTO watchlist_items (user_id, tmdb_id, title, original_title, release_date, year, poster_path, created_at)\n'
              'SELECT u.id, v.* FROM users u, (VALUES\n%s\n) AS v(tmdb_id, title, original_title, release_date, year, poster_path, created_at)\n'
              'WHERE u.username = %L\n'
              'ON CONFLICT (user_id, tmdb_id) DO UPDATE SET title = EXCLUDED.title, original_title = EXCLUDED.original_title,\n'
              '  release_date = EXCLUDED.release_date, year = EXCLUDED.year, poster_path = EXCLUDED.poster_path,\n'
              '  created_at = EXCLUDED.created_at;',
              count(*),
              string_agg(format('  (%L::bigint, %L, %L, %L, %L::bigint, %L, %L::timestamptz)',
                                w.tmdb_id, w.title, w.original_title, w.release_date, w.year, w.poster_path, w.created_at),
                         E',\n' ORDER BY w.tmdb_id),
              current_setting('hz.usuario'))
FROM watchlist_items w JOIN users u ON u.id = w.user_id
WHERE u.username = current_setting('hz.usuario')
HAVING count(*) > 0;

SELECT format(E'DELETE FROM watchlist_items WHERE user_id = (SELECT id FROM users WHERE username = %L)\n'
              '  AND tmdb_id <> ALL (ARRAY[%s]::bigint[]);',
              current_setting('hz.usuario'),
              coalesce((SELECT string_agg(w.tmdb_id::text, ',' ORDER BY w.tmdb_id) FROM watchlist_items w JOIN users u ON u.id = w.user_id
                        WHERE u.username = current_setting('hz.usuario')), ''));

-- Favoritos do perfil: troca os 5 de uma vez (a posição é única por pessoa).
SELECT format(E'\n-- Favoritos do perfil\nDELETE FROM favorite_films WHERE user_id = (SELECT id FROM users WHERE username = %L);',
              current_setting('hz.usuario'));
SELECT format(E'INSERT INTO favorite_films (user_id, "position", tmdb_id, title, release_date, year, poster_path)\n'
              'SELECT u.id, v.* FROM users u, (VALUES\n%s\n) AS v("position", tmdb_id, title, release_date, year, poster_path)\n'
              'WHERE u.username = %L;',
              string_agg(format('  (%L::bigint, %L::bigint, %L, %L, %L::bigint, %L)',
                                f.position, f.tmdb_id, f.title, f.release_date, f.year, f.poster_path), E',\n' ORDER BY f.position),
              current_setting('hz.usuario'))
FROM favorite_films f JOIN users u ON u.id = f.user_id
WHERE u.username = current_setting('hz.usuario')
HAVING count(*) > 0;

-- Preferência do sorteio
SELECT format(E'\n-- Preferência do sorteio\nDELETE FROM pick_preferences WHERE user_id = (SELECT id FROM users WHERE username = %L);',
              current_setting('hz.usuario'));
SELECT format(E'INSERT INTO pick_preferences (user_id, era, year_from, year_to, year_strict, updated_at)\n'
              'SELECT u.id, %L, %L::bigint, %L::bigint, %L::boolean, %L::timestamptz FROM users u WHERE u.username = %L;',
              p.era, p.year_from, p.year_to, p.year_strict, p.updated_at, current_setting('hz.usuario'))
FROM pick_preferences p JOIN users u ON u.id = p.user_id
WHERE u.username = current_setting('hz.usuario');

SELECT E'\nCOMMIT;\n';

-- Conferência: o resultado deve bater com os números do comentário.
SELECT format(E'-- Esperado: diário %s, quero assistir %s, favoritos %s, preferência %s\n'
              'SELECT (SELECT count(*) FROM diary_entries WHERE user_id = u.id) AS diario,\n'
              '       (SELECT count(*) FROM watchlist_items WHERE user_id = u.id) AS quero_assistir,\n'
              '       (SELECT count(*) FROM favorite_films WHERE user_id = u.id) AS favoritos,\n'
              '       (SELECT count(*) FROM pick_preferences WHERE user_id = u.id) AS preferencia\n'
              'FROM users u WHERE u.username = %L;',
              (SELECT count(*) FROM diary_entries WHERE user_id = u.id),
              (SELECT count(*) FROM watchlist_items WHERE user_id = u.id),
              (SELECT count(*) FROM favorite_films WHERE user_id = u.id),
              (SELECT count(*) FROM pick_preferences WHERE user_id = u.id),
              u.username)
FROM users u WHERE u.username = current_setting('hz.usuario');
