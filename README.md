## [NOME CANDIDATO]
**Globo: coding challenge**

====================
#### Considerações Gerais
Você deverá usar este repositório como o repo principal do projeto, i.e.,
todos os seus commits devem estar registrados aqui, pois queremos ver como
você trabalha.

Esse problema tem algumas constraints:

a) Precisamos conseguir rodar seu código em um Mac OS X ou no Ubuntu;

b) Devemos ser capazes de executar o seu código em uma VM ou máquina limpa com
   os seguintes comandos, ou algo similar:

    git clone seu-repositorio
    cd seu-repositorio
    ./configure (ou algo similar)
    make run (ou algo similar)

c) Devemos também conseguir rodar o seu código no nosso ambiente local;

Esses comandos devem ser o suficiente para configurar uma nova VM e rodar o
seu programa. Considere que o meu usuário não é root, porém tem permissão de
sudo. Podes considerar que temos instalado no meu sistema: Java, Python, Ruby
Node ou Go. Qualquer outra dependência que eu precisar você tem que prover.

O repositório contém uma [imagem](encurtador-url.png) de exemplo para a implementação da interface
que você talvez deseje usar.

**Registre tudo**: testes que forem executados, idéias que gostaria de
implementar se tivesse tempo (explique como você as resolveria, se houvesse
tempo), decisões que forem tomadas e seus porquês, arquiteturas que forem
testadas, os motivos de terem sido modificadas ou abandonadas, instruções de
deploy e instalação, etc. Crie um único arquivo COMMENTS.md ou HISTORY.md no
repositório para isso.

=====================
#### O Problema

A Globo precisa desenvolver uma aplicação encurtadora de URLs
para a WEB, com HTML/CSS/Javascript + backend usando a linguagem de programação
e ferramentas open-source da sua preferência.

O sistema deverá ter uma interface para o cadastro de novas URLs.
A interface é basicamente um campo de texto para inserir a URL
e um botão para confirmar. Ao clicar no botão, a interface deverá
exibir a URL curta que foi gerada. Ao acessar uma URL encurtada,
o sistema deve contabilizar o acesso e redirecionar para a URL original.

Por se tratar de um sistema bastante sensível para a Globo, foram levantadas
algumas questões antes da solução ser  aceita e colocada em funcionamento em produção,
para que todos envolvidos possam entender os riscos, limitações e a facilidade para
evoluções futuras.

As perguntas foram registradas no arquivo [QUESTIONS.md](QUESTIONS.md), e as respostas devem ser
registradas ali também. Quanto maior o detalhamento, melhor.

============================
#### Regras de negócio

1. Usuários podem encurtar quantas URLs quiserem, mas queremos evitar
   que sistemas automatizados tenham acesso à geração das URLs.

2. As URLs encurtadas pelo seu sistema serão usadas, entre outros lugares,
   nas matérias dos portais da Globo e em chamadas na TV. Por isto, é
   muito importante que os links estejam sempre funcionais e que o seu sistema
   seja capaz de servir um volume de requisições considerável. Leve em conta
   questões de escalabilidade e testes com relação a este aspecto.

3. É importante que o sistema guarde métricas de uso, como quais URLs mais
   acessadas a cada hora, total de acessos a URLs e total de URLs geradas.
   Esperamos que você implemente e documente a forma como essas métricas podem ser acessadas.

===============================================
#### O que será avaliado na sua solução?

1. Seu código será observado por desenvolvedores que avaliarão a
   implementação do código, simplicidade e clareza da solução, a arquitetura,
   estilo de código, testes unitários, testes funcionais, nível de automação
   dos testes, o design da interface e a documentação.

2. Sua solução será submetida a uma bateria de testes de performance para
   garantir que atende a demanda de uma chamada na TV e matérias de capa
   (performance e escalabilidade).

3. A automação da infra-estrutura também é importante. Imagine que você
   precisará fazer deploy do seu código em múltiplos servidores, então não é
   interessante ter que ficar entrando máquina por máquina para fazer o deploy
   da aplicação.

4. Avaliaremos as respostas dos questionamentos levantados no QUESTIONS.md,
   levando em conta principalmente escalabilidade, resiliência, performance
   e custo.

=============
#### Dicas

- Use ferramentas e bibliotecas open-source, mas documente as decisões e
  porquês;

- Automatize o máximo possível;

- Em caso de dúvidas, pergunte.
