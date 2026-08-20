# Plano Do Comando Pull Bases

Status: concluido
Criado em: 2026-08-20
Concluido em: 2026-08-20
Responsavel: operador

## Objetivo

Adicionar uma acao pratica para atualizar as branches locais dos projetos-base antes de criar novos workspaces.

O comando deve permitir selecionar projetos descobertos, de forma parecida com `codegrove create`, e executar um pull seguro apenas por fast-forward nos projetos selecionados.

## Problema Atual

O operador mantem as branches base, como `main` ou `master`, checked out nos repositorios usados como base para os workspaces.

Antes de criar novos workspaces, esses repositorios podem estar desatualizados. Hoje e necessario entrar manualmente em cada projeto e executar pull, o que torna o fluxo repetitivo.

## Resultado Esperado

- Novo comando `codegrove pull-bases`.
- Nova opcao no menu interativo principal para executar `pull-bases`.
- Se `--project` nao for informado, o comando mostra selecao interativa de projetos descobertos.
- Se `--project` for informado, o comando atualiza apenas os projetos indicados e nao abre selecao.
- Para cada projeto selecionado, executar `git pull --ff-only --prune` no diretorio do projeto-base.
- O comando nao deve escolher branch, trocar branch, fazer merge automatico ou rebase.
- O comando deve exibir um plano antes de executar, exceto em modo JSON quando aplicavel.
- O comando deve preservar saida JSON pura quando `--json` for usado.

## Resultado

- Adicionado comando `codegrove pull-bases`.
- Adicionada opcao `Pull base projects` no menu principal.
- O comando descobre projetos em `projectSearchRoots` e permite selecao interativa quando `--project` nao e informado.
- `--project` pode ser repetido para execucao nao interativa por nome de projeto.
- Antes do pull, cada projeto e validado como Git worktree e checado com `git status --porcelain`.
- Projetos sujos sao pulados com status `skipped` e detalhe `dirty worktree`.
- Projetos limpos executam somente `git pull --ff-only --prune`.
- O output humano mostra plano, confirmacao e resumo por projeto.
- `--json` imprime o resultado estruturado sem output humano do CodeGrove.
- `--json` exige `--project` para evitar selecao interativa e nao abre prompt de confirmacao.
- Quando `interactive.enabled=false`, o comando exige `--project` e `--yes` para evitar prompts.
- Falhas ao validar Git worktree sao reportadas como `failed`, enquanto paths que retornam `false` sao `skipped` como `not a Git worktree`.
- Falhas de `git pull` preservam stderr/stdout util no detalhe do item quando disponivel.
- Testes cobrem execucao limpa, skip por dirty worktree, falha de pull, registro do comando e presenca no menu principal.

## Escopo

- Criar comando Cobra `pull-bases`.
- Adicionar opcao `Pull base projects` no menu principal.
- Reutilizar descoberta de projetos configurada por `projectSearchRoots`.
- Reutilizar selecao interativa de projetos no mesmo estilo de `create`.
- Suportar `--project <name>` repetivel.
- Suportar `--yes` para pular confirmacao do plano.
- Suportar `--json` para resultado estruturado.
- Verificar dirty worktree antes do pull.
- Pular projetos sujos com status claro.
- Registrar resultado por projeto com status e erro quando houver.
- Atualizar `docs/commands.md` apos implementacao.

## Fora De Escopo

- Selecionar branch base no comando.
- Atualizar branches que nao estao checked out no projeto-base.
- Ler `.workspace/config.json` para decidir projetos ou branches.
- Atualizar worktrees dentro de workspaces existentes.
- Executar merge automatico.
- Executar rebase automatico.
- Executar stash ou autostash.
- Usar force update.
- Criar ou deletar branches locais.
- Adicionar configuracao global nova nesta etapa.

## Comportamento Proposto

### Comando Interativo

Quando executado sem `--project`:

```sh
codegrove pull-bases
```

Fluxo:

- Carregar config global.
- Descobrir projetos Git em `projectSearchRoots`.
- Mostrar seletor multi-select com os projetos descobertos.
- Se nenhum projeto for selecionado, encerrar com `Cancelled.` ou mensagem acionavel conforme padrao atual.
- Montar plano para os projetos selecionados.
- Mostrar plano e pedir confirmacao.
- Executar pull apenas nos itens confirmados.
- Mostrar resultado final.

### Comando Nao Interativo

Quando executado com `--project`:

```sh
codegrove pull-bases --project backend --project frontend
```

Fluxo:

- Carregar config global.
- Descobrir projetos Git em `projectSearchRoots`.
- Resolver cada nome informado por `--project`.
- Retornar erro se algum projeto informado nao for encontrado.
- Montar plano para os projetos resolvidos.
- Mostrar plano e pedir confirmacao, exceto com `--yes`.
- Executar pull nos projetos selecionados.

### Menu Principal

Adicionar uma opcao no menu interativo principal:

```text
Pull base projects
```

Ao selecionar essa opcao:

- Reutilizar o mesmo fluxo de `codegrove pull-bases` sem `--project`.
- Permitir cancelamento com o comportamento padrao atual.
- Nao exigir workspace selecionado, porque a acao atua nos projetos-base descobertos.

## Seguranca

O comando deve ser deliberadamente simples e conservador.

Regras obrigatorias:

- Antes de executar pull, chamar `git status --porcelain`.
- Se houver qualquer saida em `git status --porcelain`, pular o projeto como `skip-dirty`.
- Executar somente `git pull --ff-only --prune`.
- Nao executar `git pull` sem `--ff-only`.
- Nao executar `git merge` diretamente.
- Nao executar `git rebase`.
- Nao executar `git stash` ou `git stash push`.
- Nao trocar branch com `git checkout` ou `git switch`.
- Nao usar shell interpolation; passar argumentos como lista.
- Continuar processando os demais projetos quando um projeto falhar.
- Retornar erro ao final se houver failures reais.

## Plano E Resultado

### Plano Humano

Formato esperado:

```text
Pull Base Projects Plan

Projects
PROJECT                   ACTION        PATH
-------                   ------        ----
backend                   pull-ff-only  /Users/.../backend
frontend                  pull-ff-only  /Users/.../frontend
```

Confirmacao:

```text
Pull 2 base project(s)?
```

### Resultado Humano

Formato esperado:

```text
Pull Bases Complete
  Updated:            1
  Skipped:            1
  Failed:             0

Projects
PROJECT                   STATUS      DETAIL
-------                   ------      ------
backend                   updated     ok
frontend                  skipped     dirty worktree
```

### JSON

O modo `--json` deve imprimir apenas JSON no stdout.

Estrutura sugerida:

```json
{
  "plan": {
    "items": []
  },
  "updated": 0,
  "skipped": 0,
  "failed": 0,
  "items": []
}
```

## Arquitetura Proposta

### `internal/app/pull_bases.go`

Responsabilidades:

- Definir comando Cobra.
- Registrar flags `--project`, `--yes` e `--json`.
- Selecionar projetos interativamente quando necessario.
- Chamar construcao do plano.
- Imprimir plano e resultado humano.
- Imprimir JSON quando solicitado.
- Integrar cancelamento via `interactive.ErrCancelled`.

### `internal/workspace/pull_bases.go`

Responsabilidades:

- Definir tipos `PullBasesPlan`, `PullBasesPlanItem`, `PullBasesResult` e status por item.
- Construir plano a partir de projetos descobertos.
- Executar dirty check e pull em cada projeto.
- Contabilizar updated, skipped e failed.
- Guardar mensagens de erro por item.

### `internal/git/git.go`

Adicionar helpers simples:

- `PullFFOnlyPrune(ctx, repo string) error`

Reutilizar helpers existentes:

- `IsWorkTree`
- `IsDirty`

## Testes

Cobrir pelo menos:

- Plano com projetos selecionados.
- Execucao chama `git pull --ff-only --prune` para projeto limpo.
- Projeto sujo e pulado sem chamar pull.
- Falha de pull e registrada como failure.
- Execucao continua apos falha em um projeto.
- `--project` resolve nomes descobertos e nao abre selecao.
- Selecao interativa cancelada encerra sem erro real.
- Menu principal chama o fluxo de `pull-bases`.
- `--json` nao mistura texto humano no stdout.

## Validacao Manual

Comandos sugeridos apos implementar:

```sh
go test ./...
go run ./cmd/codegrove pull-bases --help
go run ./cmd/codegrove pull-bases --project <project> --yes
go run ./cmd/codegrove pull-bases --project <project> --json --yes
go run ./cmd/codegrove --help
git diff --check
```

## Decisoes

- Nome do comando: `pull-bases`.
- O comando atualiza somente a branch atualmente checked out em cada projeto-base.
- O mecanismo de atualizacao e `git pull --ff-only --prune`.
- Nao havera selecao de branch nesta etapa.
- A entrada no menu principal deve existir e nao depende de workspace selecionado.
