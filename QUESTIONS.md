# QUESTIONS.MD

**Quantas URLs diferentes sua aplicação suporta?**

A aplicação utiliza um algoritmo baseado em base 62 (0–9, a–z, A–Z), o que permite até `62^x` combinações, onde `x` representa o número de caracteres utilizados na URL encurtada.  
Por exemplo, com 8 caracteres, a aplicação suporta até aproximadamente 218 trilhões de URLs únicas (`62^8`). 
****

**Qual é o risco de a sua aplicação gerar 2 URLs iguais?**

O risco é praticamente nulo, pois a aplicação utiliza um gerador de IDs únicos (Snowflake), que garante unicidade global com base em timestamp, node e sequência.  
Além disso, a conversão para base 62 transforma esses IDs em URLs curtas exclusivas.
****

**Como você implementaria URLs customizadas (permitir que o usuário escolha a URL curta)?**

A funcionalidade poderia ser implementada utilizando um "alias personalizado", onde o usuário define a parte final da URL encurtada.  
Pra isso, seria necessário:

- Validar se o alias está disponível (para não colidir com outro existente);
- Restringir caracteres inválidos (ex: espaços, `@`, `#`, etc);
- Aplicar um encoder seguro e amigável para URLs (ex: converter espaços para `%20`, usar `url.PathEscape`);
- Garantir que o alias não conflite com rotas reservadas da aplicação (`/health`, `/api`, etc).

**O que acontece se um servidor da sua aplicação cair?**

Em um escalonamento horizontal, utilizando um cluster, o que aconteceria é que um servidor receberia mais carga que outro, enquanto o outro que caiu estaria sendo estabelecido, o balanceador de carga
(nginx) orquestraria a carga.
****

**O que você pode fazer para evitar ou minimizar o impacto de links quebrados?**

- Fazer rotinas que testem as URLs, veja se o acesso ainda está ocorrendo.
- Rotina para fazer limpeza de hash's e permitir que as próximas tentativas de gerar url encurtadas tenham
novos ID’s que o usuário possa utilizar, um bot poderia se encarregar disto.

**Como saber onde estes links estão sendo usados?**

É possível rastrear acessos por meio de:

- Captura do header `Referer`, que indica de onde o usuário veio
- Registro do IP de origem usando `RemoteAddr`
- Uso de middlewares para coletar e armazenar essas informações em logs ou banco

**Como você implementaria suporte a URLs de Intranet?**

Para implementar suporte a URLs de Intranet, acho que primeiro seria necessário validar se a URL pertence a um IP privado (ex: `192.168.x.x`, `10.x.x.x`, `172.16.x.x`) ou um domínio interno (`.local`, `.empresa`). Essa validação deve ser feita antes de encurtar a URL.

Para segurança, um middleware teria o papel de restringir o acesso às URLs de Intranet, garantindo que apenas usuários dentro da rede interna possam acessá-las. Caso um usuário externo tente acessar uma URL interna.
