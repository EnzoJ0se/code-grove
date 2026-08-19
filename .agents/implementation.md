# Guia Para Agentes De Implementacao

Use este guia ao implementar funcionalidades no CodeGrove.

## Regras

- Prefira mudancas pequenas, diretas e testaveis.
- Preserve comportamento dos scripts atuais, exceto quando houver plano aprovado indicando mudanca.
- Mantenha regra de negocio fora dos arquivos de comando Cobra sempre que viavel.
- Use pacotes em `internal/` para o core.
- Nao acople tmux, opencode, editor ou scripts pessoais ao core.
- Use hooks para integracoes externas.
- Execute comandos externos passando argumentos separadamente, nao por strings interpoladas em shell.
- Pergunte ao operador, individualmente, qualquer ambiguidade que mude comportamento.

## Verificacao Minima

- Rode `gofmt` nos arquivos Go alterados.
- Rode `go test ./...`.
- Quando alterar comandos, valide `go run ./cmd/codegrove --help`.
