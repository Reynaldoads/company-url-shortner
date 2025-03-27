# URL Shortener API - Glo.bo

Uma API RESTful para encurtar URLs, com cache de performance em Redis, persistência em PostgreSQL e documentação completa via Swagger.

## Índice

- [Features](#features)
- [API Documentation](#api-documentation)
- [Getting Started](#getting-started)
- [Testing](#testing)
- [PostgreSQL Views](#postgresql-views)
- [Redis Cache](#redis-cache)
- [Rate Limiting](#rate-limiting)
- [Settings](#settings)
- [Makefile Commands](#makefile-commands)
- [Troubleshooting](#troubleshooting)

---

## Features

- Encurtamento de URLs com identificadores únicos
- Redirecionamento de URLs encurtadas
- Contagem de acessos por link
- Cache com Redis para otimização de performance
- Interface frontend acessível via browser
- Documentação gerada automaticamente com Swagger

---

## API Documentation

A API é documentada com Swagger/OpenAPI.

Após subir a aplicação, acesse a documentação interativa em:

```
http://localhost/swagger/index.html
```

#### Gere os arquivos Swagger com:

Se estiver na raiz do projeto, rode:

```bash
cd server
swag init \
  --generalInfo cmd/glo.bo/main.go \
  --dir ./,./handlers,./dto \
  --output cmd/glo.bo/docs \
  --parseDependency \
  --parseInternal
```
---

## Getting Started

### Pré-requisitos

- Go 1.23 ou superior
- Docker e Docker Compose

### Configuração Inicial

1. Adicione o host personalizado da glo.bo:

```bash
sudo nano /etc/hosts
```

Inclua:

```
127.0.0.1       glo.bo
```

2. Suba o ambiente:

```bash
docker-compose up -d --build
```

3. Acesse o frontend:

```
http://localhost
```

---

## Testing

### Testes Unitários e de Integração

```bash
make test
```

---

## PostgreSQL Views

As métricas desta aplicação podem ser acessadas através de PostgresSQL Views, conforme o passo a passo abaixo:

### Acesso ao banco via CLI

```bash
docker-compose exec postgres psql -U user dbname
```

### Exemplos de consulta

```sql
SELECT * FROM total_acessos_por_url;
```

### Descrição das Views

```sql
-- Total de acessos por URL
CREATE OR REPLACE VIEW total_acessos_por_url AS
SELECT short_url_key, long_url, accesses, last_access
FROM entry
ORDER BY accesses DESC;

-- Soma do total de acessos
CREATE OR REPLACE VIEW total_acessos AS
SELECT SUM(accesses) AS total_acessos
FROM entry;

-- Total de URLs criadas
CREATE OR REPLACE VIEW total_urls_geradas AS
SELECT COUNT(*) AS total_urls
FROM entry;

-- URLs mais acessadas na última hora
CREATE OR REPLACE VIEW urls_mais_acessadas_ultima_hora AS
SELECT short_url_key, long_url, accesses, last_access
FROM entry
WHERE last_access >= NOW() - INTERVAL '1 hour'
ORDER BY accesses DESC;

-- URLs com maior número de acessos (mesmo se tiverem número igual de acessos)
CREATE OR REPLACE VIEW urls_mais_acessadas AS
SELECT short_url_key, long_url, accesses, last_access
FROM entry
WHERE accesses = (SELECT MAX(accesses) FROM entry);
```

---

## Redis Cache

Esta aplicação faz cache automático de URLs encurtadas para um redirecionamento rápido, evitando chamadas repetidas ao banco:

```bash
GET /api/entry/{short_url_key}/redirect
```

#### Como funciona:
Toda vez que uma URL é acessada, o sistema atualiza o contador de acessos no banco. Quando uma URL atingir o limite mínimo de acessos configurado, ela passa a ser armazenada no Redis. 
A partir desse momento, redirecionamentos futuros são feitos diretamente via Redis e o contador de acessos será incrementado.

## Rate Limiting
A aplicação utiliza o middleware httprate para limitar o número de requisições por IP e proteger os endpoints mais sensíveis contra abusos e uso excessivo.
Atualmente, os seguintes endpoints possuem limite de 60 requisições por minuto por IP:

```bash
POST /entry ##criação de novas URLs encurtadas

GET /entry/{key}/redirect ## redirecionamento para a URL original
```

Caso o limite seja ultrapassado, a aplicação retorna o status 429 Too Many Requests com uma mensagem personalizada indicando que o usuário excedeu o número de requisições permitidas.


## Settings
Você pode configurar o limite mínimo de acessos necessários para cachear uma URL modificando o CacheThreshold, nas configurações da aplicação (settings.go). 
também é possivel configurar o tempo em que uma determinada URL permanecerá em cache no Redis (CacheTTL).

```bash
Redis struct {
    RedisAddr      string        `default:"redis:6379"`
    CacheThreshold uint          `default:"10"`
    CacheTTL       time.Duration `default:"24h"`
}
```
Isso significa que uma URL só será cacheada após ser acessada 10 vezes ou mais.

#### Limpando o cache manualmente

```bash
docker-compose exec redis redis-cli FLUSHALL
```

---

## Makefile Commands

| Comando             | Ação                              |
|---------------------| --------------------------------- |
| `make run`          | Executa a aplicação via `main.go` |
| `make test`         | Roda todos os testes              |
| `make build`        | Realiza o build dos containers    |
| `make reset`        | Faz rebuild e reinicia containers |
| `make compose-up`   | Sobe os containers                |
| `make compose-down` | Derruba os containers com volumes |
| `make clean`        | Limpa volumes do Docker           |

## Troubleshooting

### Porta 5432 ocupada

```bash
sudo lsof -i :5432
sudo kill -9 <PID>
```
