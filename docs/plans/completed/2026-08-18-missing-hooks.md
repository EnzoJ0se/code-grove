# Plano De Hooks Faltantes

Status: concluido
Criado em: 2026-08-18
Concluido em: 2026-08-18
Responsavel: operador

## Objetivo

Finalizar os eventos de hooks que ja estavam documentados, mas ainda nao eram disparados automaticamente pelo CodeGrove.

Eventos alvo:

- `workspace.creating`
- `project.adding`

## Resultado

- `workspace.creating` passou a rodar no fluxo `codegrove create` apos confirmacao e antes de `ExecuteCreatePlan` criar diretorios, worktrees ou metadata.
- `workspace.created` continua rodando somente apos sucesso da criacao.
- `project.adding` passou a rodar no fluxo `codegrove add` apos confirmacao e antes de `ExecuteAddPlan` chamar `git worktree add`.
- `project.adding` roda somente para itens que efetivamente criam ou reutilizam worktree.
- Itens `skip-*` nao disparam `project.adding`.
- Falhas de hook abortam a acao quando `continueOnError=false`.
- O core segue sem acoplamento a tmux, opencode, editores ou scripts pessoais.

## Implementacao

- Criado helper `createHookContext` em `internal/app/create.go` para compartilhar o contexto de `workspace.creating` e `workspace.created`.
- Criado helper `runProjectAddingHooks` em `internal/app/add.go` para executar hooks por item aplicavel.
- Criado helper `isExecutableAddAction` em `internal/app/add.go` para centralizar o filtro de acoes executaveis.
- Adicionados testes em `internal/app/hooks_lifecycle_test.go` cobrindo ordem, falha, contexto e filtro de skips.
- Atualizados `docs/hooks.md` e `docs/commands.md` com a ordem dos eventos.

## Validacao

Executado com sucesso:

```sh
go test ./...
make test
go run ./cmd/codegrove create --help
go run ./cmd/codegrove add --help
go run ./cmd/codegrove hook run workspace.creating --dry-run
go run ./cmd/codegrove hook run project.adding --project backend --dry-run
```

## Criterios De Conclusao

- `workspace.creating` e disparado automaticamente pelo `create` antes de qualquer criacao.
- `project.adding` e disparado automaticamente pelo `add` antes de qualquer `git worktree add` aplicavel.
- Falhas de hook bloqueiam a acao quando `continueOnError=false`.
- Hooks nao rodam para itens pulados.
- Testes automatizados cobrem os novos disparos.
- Validacao passa.
