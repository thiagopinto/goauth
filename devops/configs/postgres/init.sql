-- Inicialização do banco de dados
-- Este script roda automaticamente na primeira inicialização

-- Criar extensões úteis
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Criar usuário para a aplicação (se necessário)
-- DO $
-- BEGIN
--     IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'myapi_app_user') THEN
--         CREATE ROLE myapi_app_user WITH LOGIN PASSWORD 'app_password';
--     END IF;
-- END
-- $;

-- Configurações de performance para desenvolvimento
ALTER SYSTEM SET shared_preload_libraries = 'pg_stat_statements';
ALTER SYSTEM SET pg_stat_statements.track = 'all';

-- Mensagem de sucesso
SELECT 'Database initialized successfully!' as message;