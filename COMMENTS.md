# COMMENTS.MD

## Ideias que seriam implementadas com mais tempo

- **Dashboard de Analytics:** permitir visualização dos acessos por data, origem (referrer) e IP, bem como as queries feitas nas views do postgres. 
- **Expiração de URLs:** adicionar TTL por URL para auto-expiração e permitir limpezas automáticas com bots.
- **Uso de alias:** permitir que usuários personalizem a uma URL encurtada validem em tempo real.
- **Monitoramento da aplicalçao** utilizaria o New Relic para identificar gargalos em tempo real, spikes de error HTTP, latência de endpoints, entre outros. 

## Decisões tomadas e porquês

- **Uso de Base62 para gerar chaves curtas:** por ser compacta e URL-safe sem necessidade de encoding adicional.
- **Uso de Snowflake para IDs:** garante unicidade distribuída e escalabilidade futura.
- **Uso de Redis para cache:** reduz leitura no banco e melhora performance de redirecionamentos com alto volume.
- **Definição de `CacheThreshold`:** o valor padrão foi `10`, evitando cache de URLs pouco acessadas e economizando memória.
- **Atualização assíncrona dos acessos (via goroutine):** para não bloquear redirecionamento quando a URL estiver no cache.
- **Escolha de uso do HTTP status code 302 no redirecionamento**: foi feita de forma intencional, ao invés de um 301 (Moved Permanently), pelos seguintes motivos:

  - Evitar cache permanente no navegador ou em crawlers:
  Um 301 informa que o redirecionamento é definitivo, e isso pode fazer com que navegadores e serviços intermediários não voltem a consultar a aplicação nas próximas vezes, pulando a contagem de acessos.

  - Manter o controle de métricas de uso:
Com 302, cada clique continua sendo registrado na aplicação, permitindo a incrementação correta de acessos no banco e no Redis.

## Arquiteturas testadas / alteradas

- Primeira versão do projeto usava apenas banco de dados, então decidi adicionar o Redis como cache para otimizar o acesso às URLs mais utilizadas.
- De início eu utilizei uma abordagem do rate limit direto no nginx (https://blog.nginx.org/blog/rate-limiting-nginx), mas vi que ficaria mais simples de entender utilizando uma abordagem direta nos handlers com o httprate. 

