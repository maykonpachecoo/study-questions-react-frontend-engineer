# eng-front-question

Quiz de terminal para treinar e evoluir de desenvolvedor frontend Júnior a
Sênior, com foco em **React, Next.js e TypeScript**. Escrito em Go, sem
nenhuma dependência externa — compila em um único binário estático que roda
em qualquer máquina.

129 perguntas cobrindo desde fundamentos (JS, HTML/CSS, React básico) até
tópicos de sênior (arquitetura, design patterns, performance, segurança,
observabilidade, monorepos, GraphQL, liderança técnica). Cada pergunta tem
uma explicação da resposta certa e uma referência de onde estudar o assunto
a fundo (doc oficial, MDN, artigo). **Importante:** o quiz é uma ferramenta
de revisão e fixação, não substitui a prática — para virar de fato um
engenheiro frontend é preciso também construir projetos reais, ler código
de outras pessoas e errar/debugar na prática.

## Build

Requer o [Go](https://go.dev/dl/) instalado (qualquer versão 1.21+).

```bash
go build -o eng-front .
```

Isso gera o binário `eng-front` na pasta atual. Você pode copiá-lo para
qualquer lugar (`~/bin`, `/usr/local/bin`, outra máquina do mesmo sistema
operacional/arquitetura, etc.) e rodar de qualquer diretório:

```bash
./eng-front
```

Para rodar sem gerar o binário, durante o desenvolvimento:

```bash
go run .
```

### Cross-compilar para outro sistema operacional

```bash
GOOS=windows GOARCH=amd64 go build -o eng-front.exe .
GOOS=darwin  GOARCH=arm64 go build -o eng-front-mac .
```

## Como funciona

Ao rodar, o app abre um menu no terminal:

1. **Continuar estudando** — escolha o nível (Júnior, Pleno, Sênior ou
   Todos) e o modo (próximas perguntas não respondidas, ou só praticar as
   que você errou). As perguntas são de múltipla escolha (A, B, C, D); ao
   responder, o app mostra na hora se acertou ou errou e um resumo
   explicando a resposta certa.
2. **Ver meu progresso** — mostra uma árvore por nível → tópico, com quantas
   perguntas você já acertou de cada um.
3. **Revisar respostas** — lista tudo o que você já respondeu; escolha uma
   para ver a pergunta, sua resposta, o gabarito, a explicação e a
   referência de estudo de novo.
4. **Resetar progresso** — apaga tudo, só um nível, só um tópico, ou a
   resposta de uma pergunta específica. Sempre pede confirmação antes de
   apagar.
5. **Sair**.

## Onde fica salvo o progresso

Suas respostas são salvas em `~/.eng-front-question/progress.json`,
independente de onde o binário é executado — então dá pra mover o binário
de pasta ou rodá-lo de qualquer lugar que o progresso continua o mesmo.

## Adicionando novas perguntas

O banco de perguntas fica em código, em `internal/data/questions_junior.go`,
`questions_pleno.go` e `questions_senior.go`. Basta adicionar um novo item
ao slice seguindo o mesmo formato (`ID`, `Level`, `Topic`, `Prompt`,
`Options`, `Correct`, `Explanation`, `Reference`) — não precisa migrar
nenhum banco de dados, o progresso salvo é só uma lista de tentativas
referenciando o `ID` da pergunta. Rode `go test ./internal/data/...` depois
de editar para garantir que não há IDs duplicados nem campos faltando.
