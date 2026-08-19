# Plano Inicial Do CodeGrove

Status: concluido
Criado em: 2026-08-18
Responsavel: operador

## Progresso

Concluido nesta execucao:

- Module Go inicializado com `github.com/enzojose/code-grove`.
- Cobra e YAML adicionados ao projeto.
- `AGENTS.md` criado em portugues.
- Guias em `.agents/` criados em portugues.
- Docs iniciais em `docs/` criadas em portugues.
- Estrutura base em `cmd/codegrove` e `internal/` criada.
- Comandos implementados: `init`, `config path`, `config show`, `list`, `discover`, `create`, `add`, `edit`, `bootstrap`, `open`, `remove-project`, `remove`, `info`, `menu`, `hook run`.
- Skeletons de `remove-project`, `remove` e `info` substituidos por comportamento real.
- Pacotes iniciais criados: `app`, `bootstrap`, `config`, `discovery`, `git`, `hooks`, `interactive`, `metadata`, `run`, `safety`, `workspace`.
- `create` separado em arquivos proprios: `internal/app/create.go` e `internal/workspace/create.go`.
- `add` separado em arquivos proprios: `internal/app/add.go` e `internal/workspace/add.go`.
- `edit` implementado como submenu fino em `internal/app/edit.go`, reutilizando o fluxo de `add`.
- `bootstrap` implementado em `internal/app/bootstrap.go` e `internal/bootstrap/bootstrap.go` usando `copyRules` e `bootstrapCommands` configuraveis.
- `add` passou a executar bootstrap real quando `bootstrap.onAdd=true`, exceto com `--no-bootstrap`.
- `create` passou a executar bootstrap real quando `bootstrap.onCreate=true`, exceto com `--no-bootstrap`.
- `remove-project` implementado com dirty checks, `git worktree remove`, hooks `project.removing`/`project.removed` e atualizacao de metadata.
- `remove` implementado com validacao de filho direto, bloqueio de linked worktrees sujos, remocao de metadata e segunda confirmacao para conteudo restante.
- `info` implementado com leitura de metadata, status de linked worktrees e listagem de conteudo restante.
- `edit` agora delega `Remove projects` para `remove-project` e `Show info` para `info`.
- Fallback interativo built-in numerado implementado em `internal/interactive`, mantendo `fzf` como prioridade quando configurado e disponivel.
- Testes iniciais adicionados para `bootstrap`, `config`, `discovery`, `hooks`, `interactive`, `metadata`, `safety`, `workspace create`, `workspace add`, `workspace remove-project`, `workspace remove` e `app edit`.
- Testes de integracao com repositorios Git temporarios cobrem criacao de worktree, remocao limpa, bloqueio de dirty worktree e clone Git normal como conteudo restante.

Ainda pendente:

- Nao ha pendencias deste plano inicial.

## Objetivo

Iniciar o CodeGrove como uma CLI pequena, pragmatica e escrita em Go para gerenciar Git worktrees e workspaces de desenvolvimento.

A primeira implementacao deve preservar o comportamento ja validado nos scripts atuais, separando integracoes pessoais, como tmux, para hooks configuraveis.

## Contexto

O CodeGrove nasce a partir dos scripts existentes em `~/.scripts/workspace` e dos scripts de setup em `~/.scripts/tmux`.

Comportamentos atuais que devem ser preservados:

- Gerenciar workspaces em `~/Development/workspaces`.
- Descobrir projetos-base em `~/Development/projects` e `~/Work/Development`.
- Criar um Git worktree por projeto selecionado dentro do workspace.
- Usar o nome do workspace como branch de trabalho padrao.
- Persistir metadata em `.workspace/config.json`.
- Fazer bootstrap dos worktrees copiando arquivos locais de configuracao e executando comandos de setup por projeto.
- Bloquear remocoes inseguras quando worktrees tiverem alteracoes locais.
- Manter selecao interativa com `fzf` no MVP.
- Remover comportamento especifico de tmux do core e mover para hooks/callbacks.

## Decisoes Iniciais

- Linguagem: Go.
- Framework de CLI: Cobra.
- Nome do binario: `codegrove`.
- Module path: `github.com/enzojose/code-grove`.
- Caminho da configuracao global: `~/.config/codegrove/config.yaml`.
- Caminho da metadata por workspace: `<workspace>/.workspace/config.json`, mantendo compatibilidade com os scripts atuais.
- Interatividade no MVP: adapter externo para `fzf`; fallback built-in numerado pode vir depois.
- Implementacao Git: chamar o executavel `git`, sem embutir uma biblioteca Git no primeiro momento.
- Hooks: callbacks configurados em YAML que executam comandos externos.
- Tmux: nao faz parte do core; deve ser executado por hooks ou scripts existentes.

## Fora Do Escopo Da Primeira Implementacao

- TUI completa com Bubble Tea.
- Formula Homebrew.
- Pipeline de release com GitHub Actions.
- Sistema de plugins.
- Suporte Windows.
- Substituir todos os scripts atuais de uma vez.
- Implementar Git internamente sem depender do binario `git`.

## Setup Do Repositorio

### Projeto Go

Inicializar o module:

```sh
go mod init github.com/enzojose/code-grove
```

Adicionar Cobra:

```sh
go get github.com/spf13/cobra
```

Adicionar suporte a YAML:

```sh
go get gopkg.in/yaml.v3
```

Dependencias opcionais futuras:

- `github.com/stretchr/testify` para testes.
- `github.com/charmbracelet/huh` se a UI interativa evoluir alem de `fzf`.
- `github.com/charmbracelet/bubbletea` somente se uma TUI completa se tornar necessaria.

### Estrutura Inicial De Arquivos

Criar esta estrutura:

```text
.
├── AGENTS.md
├── cmd/
│   └── codegrove/
│       └── main.go
├── docs/
│   ├── architecture.md
│   ├── commands.md
│   ├── configuration.md
│   ├── hooks.md
│   ├── agents.md
│   └── plans/
│       ├── active/
│       └── completed/
├── .agents/
│   ├── code-review.md
│   ├── implementation.md
│   ├── planning.md
│   └── testing.md
├── internal/
│   ├── app/
│   │   ├── root.go
│   │   └── create.go
│   ├── bootstrap/
│   ├── config/
│   ├── discovery/
│   ├── git/
│   ├── hooks/
│   ├── interactive/
│   ├── metadata/
│   ├── safety/
│   └── workspace/
│       ├── workspace.go
│       └── create.go
├── README.md
└── go.mod
```

Manter pacotes em `internal/` ate existir uma necessidade concreta de expor uma API Go publica.

### Organizacao Por Acao

Acoes maiores devem ficar em arquivos proprios dentro do pacote correspondente.

No pacote `internal/app`:

- `root.go`: root command, wiring geral e helpers compartilhados pequenos.
- `create.go`: comando Cobra `codegrove create` e helpers de apresentacao/selecao ligados a esse comando.
- `add.go`: comando Cobra `codegrove add`.
- `remove.go`: futuro comando Cobra `codegrove remove`.
- `bootstrap.go`: comando Cobra `codegrove bootstrap`.
- `open.go`: futuro comando Cobra `codegrove open`, se crescer alem do tamanho atual.

No pacote `internal/workspace`:

- `workspace.go`: tipos basicos, `List`, `Resolve` e helpers gerais de workspace.
- `create.go`: tipos e servicos de criacao, como `CreatePlan`, `BuildCreatePlan` e `ExecuteCreatePlan`.
- `add.go`: logica de adicionar projetos a workspace existente.
- `remove.go`: futura logica de remocao segura de workspace.
- `remove_project.go`: futura logica de remocao de projetos especificos.

Regra: nao concentrar varias acoes em `workspace.go` ou `root.go`. Esses arquivos devem permanecer pequenos e servir como base/wiring do pacote.

## Setup Do AGENTS.md

Criar o `AGENTS.md` na raiz com regras especificas do projeto para agentes de IA.

O arquivo deve estar em portugues e incluir:

- Descricao do projeto.
- Comandos de desenvolvimento.
- Visao geral da arquitetura.
- Regras de seguranca para codigo de remocao de workspaces.
- Exigencia de preservar compatibilidade com `.workspace/config.json`.
- Exigencia de manter tmux, opencode, editor e automacoes pessoais fora do core, usando hooks.
- Expectativas de testes.
- Expectativas de atualizacao de documentacao.

Secoes sugeridas:

```text
# AGENTS

## Projeto
## Comandos
## Arquitetura
## Areas Criticas De Seguranca
## Configuracao
## Hooks
## Testes
## Documentacao
## Estilo De Codigo
```

Instrucoes criticas de seguranca:

- Nunca enfraquecer checagens de dirty worktree.
- Nunca apagar paths fora de `workspacesRoot`.
- Nunca confiar em symlinks sem validacao explicita.
- Nunca adicionar remocao forçada como comportamento padrao.
- Preservar confirmacao antes de acoes destrutivas.
- Preservar segunda confirmacao para conteudo restante que nao seja worktree.

## Setup Da Pasta `.agents/`

Criar documentacoes especificas para agentes em `.agents/`.

Todas essas documentacoes devem estar em portugues. Nomes de arquivos, comandos, pacotes e entidades tecnicas permanecem em ingles.

### `.agents/planning.md`

Objetivo: orientar agentes que produzem planos.

Incluir:

- Usar `docs/plans/active` para planos ativos.
- Mover planos finalizados para `docs/plans/completed` somente quando solicitado ou apos verificacao de conclusao.
- Planos devem listar decisoes abertas separadamente.
- Planos devem definir passos de verificacao.
- Planos nao devem assumir decisoes ambiguas de produto.
- Toda duvida ou ambiguidade deve ser perguntada ao operador individualmente.

### `.agents/implementation.md`

Objetivo: orientar agentes de implementacao.

Incluir:

- Preferir mudancas pequenas e testaveis.
- Manter regra de negocio fora dos arquivos de comando Cobra.
- Usar pacotes em `internal/` para comportamento de core.
- Usar wrappers para execucao de comandos externos.
- Preservar comportamento dos scripts atuais, exceto quando houver plano aprovado dizendo o contrario.
- Nao acoplar tmux ao core de workspace.
- Perguntar ao operador, de forma individual, qualquer ambiguidade que impacte comportamento.

### `.agents/testing.md`

Objetivo: orientar agentes de teste.

Incluir:

- Testar unitariamente logica pura de path, nome, config e metadata.
- Usar diretorios temporarios para testes com workspace e Git.
- Evitar tocar `~/Development/workspaces` real durante testes.
- Testar fortemente as checagens de seguranca de remocao.
- Usar fake command runners sempre que possivel.

### `.agents/code-review.md`

Objetivo: orientar agentes de review.

Incluir:

- Priorizar riscos de perda de dados.
- Revisar escaping e passagem de argumentos em execucao de comandos.
- Revisar checagens de path containment.
- Revisar paridade entre comportamento interativo e nao interativo.
- Revisar compatibilidade de config e metadata.

## Setup Da Pasta `docs/`

### `docs/architecture.md`

Documentar a arquitetura planejada:

```text
CLI layer -> app services -> domain packages -> infrastructure wrappers
```

Incluir responsabilidades por pacote e direcao de dependencias.

### `docs/commands.md`

Documentar todos os comandos da CLI, flags, exemplos e comportamento interativo.

### `docs/configuration.md`

Documentar `~/.config/codegrove/config.yaml`, defaults e exemplos.

### `docs/hooks.md`

Documentar hooks suportados, variaveis de template, variaveis de ambiente e exemplos usando scripts tmux.

### `docs/agents.md`

Documentar como operadores humanos devem usar agentes neste repositorio.

Incluir:

- Onde registrar planos.
- Qual contexto ler primeiro.
- Quais docs atualizar apos mudancas de codigo.
- Como solicitar reviews.

## Arquitetura

### Camadas

```text
cmd/codegrove
  Faz parsing dos argumentos da CLI e delega para app services.

internal/app
  Coordena use cases como create, add, remove, bootstrap e open.

internal/workspace
  Tipos de dominio e operacoes de alto nivel de workspace.

internal/discovery
  Encontra repositorios Git nos search roots configurados.

internal/git
  Encapsula execucao do comando `git`.

internal/config
  Carrega, valida e aplica defaults da configuracao global.

internal/metadata
  Le e escreve `.workspace/config.json`.

internal/bootstrap
  Aplica copy rules e bootstrap commands.

internal/hooks
  Executa callbacks de lifecycle configurados.

internal/interactive
  Fornece adapters para select, input, multiselect e confirm.

internal/safety
  Centraliza path containment, dirty worktree checks e guardrails para acoes destrutivas.
```

### Direcao Das Dependencias

Manter as dependencias fluindo nesta direcao:

```text
cmd -> app -> workspace/bootstrap/discovery/hooks -> git/config/metadata/interactive/safety
```

Evitar estes acoplamentos:

- `workspace` nao deve conhecer Cobra.
- `workspace` nao deve conhecer tmux.
- `bootstrap` nao deve conhecer Cobra.
- `hooks` nao deve conter scripts pessoais hardcoded.
- `git` nao deve ler a configuracao global diretamente.

### Command Runner

Criar uma abstracao pequena para comandos externos:

```go
type Runner interface {
    Run(ctx context.Context, dir string, name string, args ...string) error
    Output(ctx context.Context, dir string, name string, args ...string) ([]byte, error)
}
```

Usar essa abstracao para:

- `git`
- `fzf`
- bootstrap commands
- hooks

Isso facilita testes e evita interpolacao insegura de shell quando argumentos podem ser passados diretamente.

## Configuracao Global

Arquivo de configuracao:

```text
~/.config/codegrove/config.yaml
```

Formato inicial:

```yaml
workspacesRoot: ~/Development/workspaces

projectSearchRoots:
  - ~/Development/projects
  - ~/Work/Development

projectSearchDepth: 4

git:
  remoteName: origin
  baseBranchPriority:
    - main
    - master
  reuseExistingBranch: true
  createBranchIfMissing: true
  branchNameTemplate: "{{ workspace.name }}"

interactive:
  enabled: true
  selector: fzf

bootstrap:
  onCreate: false
  onAdd: true

copyRules:
  - from: .env
    to: .env
    ifMissing: true
  - from: src/environments/environment.ts
    to: src/environments/environment.ts
    ifMissing: true
  - from: .phpactor.json
    to: .phpactor.json
    ifMissing: true
  - from: .cursor
    to: .cursor
    ifMissing: true
  - from: .claude
    to: .claude
    ifMissing: true
  - from: .agents
    to: .agents
    ifMissing: true

bootstrapCommands:
  - name: npm-install
    command: npm
    args:
      - i
    when:
      files:
        - package.json
      missingFiles:
        - artisan

  - name: composer-install
    command: composer
    args:
      - install
    when:
      files:
        - composer.json

  - name: laravel-config-cache
    command: php
    args:
      - artisan
      - config:cache
    when:
      files:
        - artisan
        - composer.json

hooks:
  workspace.opened:
    - command: ~/.scripts/tmux/tmux-setup-env
      args:
        - --workspace
        - "{{ workspace.path }}"

  workspace.created:
    - command: ~/.scripts/tmux/tmux-setup-env
      args:
        - --workspace
        - "{{ workspace.path }}"
        - --bootstrap

safety:
  requireConfirmation: true
  blockRemoveWithDirtyProjects: true
  allowForceRemove: false
  onlyRemoveDirectChildren: true
  confirmLeftoverDeletion: true
```

## Metadata Do Workspace

Arquivo de metadata:

```text
<workspace>/.workspace/config.json
```

Formato inicial:

```json
{
  "version": 1,
  "workspaceName": "task_123",
  "workBranch": "task_123",
  "baseBranch": "main",
  "bootstrapOnAdd": true,
  "createdAt": "2026-08-18T12:00:00-0300",
  "projects": [
    {
      "name": "backend",
      "source": "~/Work/Development/backend",
      "path": "~/Development/workspaces/task_123/backend",
      "baseBranch": "main",
      "workBranch": "task_123"
    }
  ]
}
```

Preservar compatibilidade com os campos atuais:

- `version`
- `workspaceName`
- `workBranch`
- `baseBranch`
- `bootstrapOnAdd`
- `createdAt`

Adicionar `projects` e permitido porque os scripts atuais ignoram campos desconhecidos.

## Hooks

Hooks sao comandos externos configurados pelo usuario.

Eventos inicialmente suportados:

- `workspace.creating`
- `workspace.created`
- `workspace.opened`
- `workspace.removing`
- `workspace.removed`
- `project.adding`
- `project.added`
- `project.removing`
- `project.removed`
- `project.bootstrap`

Formato de cada hook:

```yaml
command: ~/.scripts/tmux/tmux-setup-env
args:
  - --workspace
  - "{{ workspace.path }}"
cwd: "{{ workspace.path }}"
env:
  EXAMPLE: value
timeout: 30s
continueOnError: false
enabled: true
```

Variaveis de template:

- `{{ workspace.name }}`
- `{{ workspace.path }}`
- `{{ workspace.branch }}`
- `{{ workspace.baseBranch }}`
- `{{ project.name }}`
- `{{ project.path }}`
- `{{ project.source }}`
- `{{ project.baseBranch }}`
- `{{ project.workBranch }}`

Variaveis de ambiente expostas aos hooks:

- `CODEGROVE_WORKSPACE_NAME`
- `CODEGROVE_WORKSPACE_PATH`
- `CODEGROVE_PROJECT_NAME`
- `CODEGROVE_PROJECT_PATH`
- `CODEGROVE_PROJECT_SOURCE`
- `CODEGROVE_BASE_BRANCH`
- `CODEGROVE_WORK_BRANCH`

## Menu Interativo

O menu deve ser uma camada fina sobre os mesmos app services usados pelos comandos diretos.

Entrypoints padrao:

```sh
codegrove
codegrove menu
```

Menu inicial:

```text
Open workspace
Create workspace
Edit workspace
Bootstrap workspace
Remove workspace
List workspaces
Exit
```

O menu nao deve duplicar regra de negocio. Ele deve chamar os mesmos app services usados por:

- `codegrove open`
- `codegrove create`
- `codegrove add`
- `codegrove remove-project`
- `codegrove bootstrap`
- `codegrove remove`
- `codegrove list`

Selector inicial:

- Usar `fzf` quando disponivel e configurado.
- Usar fallback built-in numerado quando `fzf` nao estiver instalado.
- Permitir `interactive.selector: builtin` para forcar prompts numericos.

## Comandos

### `codegrove`

Sem argumentos, abre o menu interativo.

Equivalente a:

```sh
codegrove menu
```

### `codegrove menu`

Abre o menu interativo.

Flags:

- `--selector <name>`: sobrescreve o selector configurado apenas nesta execucao.

### `codegrove init`

Cria o arquivo de configuracao global se ele ainda nao existir.

Exemplos:

```sh
codegrove init
codegrove init --print
codegrove init --force
```

Flags:

- `--print`: imprime a config padrao em stdout sem escrever arquivo.
- `--force`: sobrescreve config existente apos confirmacao.

### `codegrove config path`

Imprime o caminho resolvido da configuracao global.

Exemplo:

```sh
codegrove config path
```

### `codegrove config show`

Imprime a configuracao carregada com defaults aplicados.

Exemplo:

```sh
codegrove config show
```

### `codegrove list`

Lista workspaces em `workspacesRoot`.

Exemplos:

```sh
codegrove list
codegrove ls
```

Flags:

- `--json`: imprime JSON.
- `--path`: imprime apenas paths dos workspaces.

### `codegrove discover`

Lista projetos Git descobertos nos search roots configurados.

Exemplos:

```sh
codegrove discover
codegrove discover --json
```

Flags:

- `--json`: imprime JSON.
- `--root <path>`: sobrescreve/adiciona search root nesta execucao. Repeatable.
- `--depth <n>`: sobrescreve profundidade de busca.

### `codegrove create [name]`

Cria um workspace e adiciona projetos selecionados como Git worktrees.

Exemplos:

```sh
codegrove create
codegrove create task_123
codegrove create task_123 --base main
codegrove create task_123 --project backend --project frontend
```

Flags:

- `--base <branch>`: usa a mesma branch base para os projetos selecionados.
- `--project <name>`: adiciona projeto por nome sem selecao interativa. Repeatable.
- `--yes`: pula confirmacoes nao destrutivas onde for seguro.
- `--no-bootstrap`: desativa bootstrap nesta execucao.
- `--open`: executa o fluxo de open apos a criacao.
- `--json`: imprime resultado em JSON.

Comportamento:

- Perguntar nome do workspace quando ausente.
- Sanitizar nome do workspace para uso como path e branch.
- Descobrir projetos candidatos.
- Selecionar projetos interativamente quando `--project` nao for informado.
- Resolver branch base pela prioridade configurada.
- Montar execution plan.
- Confirmar antes de criar worktrees.
- Criar metadata do workspace.
- Executar hooks `workspace.created`.
- Se `--open` for usado, executar hooks `workspace.opened` apos a criacao.

### `codegrove open [workspace]`

Resolve um workspace e executa o hook `workspace.opened`.

Exemplos:

```sh
codegrove open
codegrove open task_123
```

Flags:

- `--print-path`: imprime path do workspace e nao executa hooks.
- `--no-hooks`: pula hooks e imprime path.

Comportamento:

- Se nenhum workspace for informado, selecionar interativamente.
- Se nao existir hook `workspace.opened`, imprimir o path do workspace.

### `codegrove edit [workspace]`

Abre submenu interativo para editar um workspace.

Submenu:

```text
Add projects
Remove projects
Bootstrap projects
Show info
Back
```

Este comando deve delegar para os app services usados por `add`, `remove-project`, `bootstrap` e `info`.

### `codegrove add [workspace]`

Adiciona projetos a um workspace existente.

Exemplos:

```sh
codegrove add
codegrove add task_123
codegrove add task_123 --project backend
```

Flags:

- `--project <name>`: adiciona por nome de projeto. Repeatable.
- `--base <branch>`: sobrescreve branch base.
- `--yes`: pula confirmacao onde for seguro.
- `--no-bootstrap`: pula bootstrap dos projetos adicionados.
- `--json`: imprime resultado em JSON.

Comportamento:

- Ler metadata do workspace.
- Usar `baseBranch` da metadata como preferencia quando presente.
- Usar o nome do workspace ou `workBranch` da metadata como nome da branch.
- Pular destinos de projetos que ja existem.
- Reutilizar branch existente quando configurado.
- Criar branch quando ausente e configurado.
- Executar bootstrap dos projetos adicionados quando habilitado.
- Executar hooks `project.added`.

### `codegrove remove-project [workspace]`

Remove projetos selecionados de um workspace.

Exemplos:

```sh
codegrove remove-project task_123
codegrove remove-project task_123 --project backend
```

Flags:

- `--project <name>`: remove por nome de projeto. Repeatable.
- `--yes`: pula confirmacao somente apos dirty checks passarem.
- `--json`: imprime resultado em JSON.

Comportamento:

- Selecionar projetos interativamente quando nenhum projeto for informado.
- Bloquear remocao se existirem alteracoes locais.
- Remover linked worktrees com `git worktree remove`.
- Executar `project.removing` antes da remocao.
- Executar `project.removed` apos a remocao.

### `codegrove bootstrap [workspace]`

Executa bootstrap dos projetos dentro de um workspace.

Exemplos:

```sh
codegrove bootstrap
codegrove bootstrap task_123
codegrove bootstrap task_123 --only backend --only frontend
codegrove bootstrap task_123 --dry-run
```

Flags:

- `--only <project>`: executa bootstrap apenas no projeto informado. Repeatable.
- `--dry-run`: imprime copy rules e comandos planejados sem executar.
- `--json`: imprime resultado em JSON.

Comportamento:

- Resolver projeto-base a partir de Git common dir.
- Aplicar copy rules configuradas do projeto-base para o worktree.
- Executar bootstrap commands configurados quando condicoes forem atendidas.
- Executar hooks `project.bootstrap`.

### `codegrove remove [workspace]`

Remove um workspace inteiro com seguranca.

Exemplos:

```sh
codegrove remove
codegrove remove task_123
```

Alias:

```sh
codegrove rm task_123
```

Flags:

- `--yes`: pula confirmacao final somente apos todas as checagens de seguranca passarem.
- `--json`: imprime resultado em JSON.

Comportamento:

- Validar nome do workspace.
- Resolver paths fisicos.
- Garantir que o workspace e filho direto de `workspacesRoot`.
- Encontrar projetos Git filhos diretos.
- Separar linked worktrees de clones Git normais.
- Bloquear quando linked worktrees tiverem alteracoes locais.
- Confirmar plano de remocao.
- Remover linked worktrees com `git worktree remove`.
- Remover metadata `.workspace`.
- Tentar `rmdir` no root do workspace.
- Se existirem arquivos restantes, lista-los e exigir segunda confirmacao antes de apaga-los.
- Executar hooks `workspace.removing` e `workspace.removed`.

### `codegrove info [workspace]`

Mostra metadata do workspace e status dos projetos.

Exemplos:

```sh
codegrove info task_123
codegrove info task_123 --json
```

Flags:

- `--json`: imprime JSON.

### `codegrove hook run <event> [workspace]`

Executa hooks configurados manualmente.

Exemplos:

```sh
codegrove hook run workspace.opened task_123
codegrove hook run workspace.created task_123
```

Flags:

- `--project <name>`: fornece contexto de projeto para hooks de projeto.
- `--dry-run`: imprime comandos renderizados sem executar.

## Fases De Implementacao

### Fase 1: Project Skeleton

Tarefas:

- Executar `go mod init github.com/enzojose/code-grove`.
- Adicionar Cobra.
- Adicionar dependencia YAML.
- Criar `cmd/codegrove/main.go`.
- Criar `internal/config`.
- Criar `internal/app`.
- Criar root command e version command.
- Adicionar `go test ./...` como verificacao base.

Verificacao:

```sh
go test ./...
go run ./cmd/codegrove --help
```

### Fase 2: Config E Base De Documentacao

Tarefas:

- Criar `AGENTS.md` em portugues.
- Criar guias em `.agents/*.md` em portugues.
- Criar `docs/architecture.md` em portugues.
- Criar `docs/commands.md` em portugues.
- Criar `docs/configuration.md` em portugues.
- Criar `docs/hooks.md` em portugues.
- Criar `docs/agents.md` em portugues.
- Implementar `codegrove init`.
- Implementar `codegrove config path`.
- Implementar `codegrove config show`.

Verificacao:

```sh
go test ./...
go run ./cmd/codegrove init --print
go run ./cmd/codegrove config path
go run ./cmd/codegrove config show
```

### Fase 3: Workspace List E Discovery

Tarefas:

- Implementar listagem de workspaces.
- Implementar discovery de projetos.
- Implementar expansao de path com `~`.
- Implementar profundidade de busca.
- Implementar ignore paths.
- Adicionar saida JSON onde for util.

Verificacao:

```sh
go test ./...
go run ./cmd/codegrove list
go run ./cmd/codegrove discover
```

### Fase 4: Interactive Adapter

Tarefas:

- Definir interface `Prompter`.
- Implementar adapter para `fzf`.
- Implementar prompts de confirmacao e input.
- Implementar `codegrove menu`.
- Fazer root command abrir menu quando nenhum argumento for informado.

Verificacao:

```sh
go test ./...
go run ./cmd/codegrove menu
```

### Fase 5: Create Workspace

Tarefas:

- Implementar sanitizacao de nome do workspace.
- Implementar deteccao de branch base.
- Implementar checagem de existencia de branch.
- Implementar plano de criacao de worktree.
- Implementar execucao de `git worktree add`.
- Escrever `.workspace/config.json`.
- Implementar `codegrove create`.

Verificacao:

```sh
go test ./...
```

A verificacao manual deve usar repositorios temporarios, nao projetos reais.

### Fase 6: Hooks

Tarefas:

- Implementar modelo de config dos hooks.
- Implementar renderizacao de templates.
- Implementar env vars dos hooks.
- Implementar runner de hooks.
- Implementar eventos `workspace.created` e `workspace.opened`.
- Implementar `codegrove hook run`.

Verificacao:

```sh
go test ./...
go run ./cmd/codegrove hook run workspace.opened <test-workspace> --dry-run
```

### Fase 7: Open Workspace

Tarefas:

- Implementar `codegrove open`.
- Selecionar workspace interativamente quando ausente.
- Executar hook `workspace.opened`.
- Imprimir path quando nenhum hook existir.

Verificacao:

```sh
go test ./...
go run ./cmd/codegrove open <test-workspace> --print-path
```

### Fase 8: Add E Edit Workspace

Status: concluida para o escopo atual. `codegrove add` foi implementado e `codegrove edit` foi implementado como submenu fino. Acoes internas ainda dependem dos comandos futuros `remove-project`, `bootstrap` e `info`.

Tarefas:

- Implementar `codegrove add`. Concluido.
- Implementar submenu interativo de `codegrove edit`. Concluido.
- Ler metadata do workspace antes de adicionar projetos.
- Adicionar projetos selecionados ao workspace existente.
- Executar bootstrap on add quando habilitado.
- Executar hooks de projeto.

Verificacao:

```sh
go test ./...
```

A verificacao manual deve usar repositorios temporarios.

### Fase 9: Bootstrap

Status: concluida para o escopo atual. `codegrove bootstrap` usa `copyRules` e `bootstrapCommands` da config global.

Tarefas:

- Implementar copy rules. Concluido.
- Implementar condition matching para bootstrap commands. Concluido.
- Implementar dry-run. Concluido.
- Implementar filtro de projetos com `--only`. Concluido.
- Implementar `codegrove bootstrap`. Concluido.

Verificacao:

```sh
go test ./...
go run ./cmd/codegrove bootstrap <test-workspace> --dry-run
```

### Fase 10: Safe Removal

Status: concluida.

Tarefas:

- Implementar helpers de path safety.
- Implementar deteccao de worktree.
- Implementar deteccao de dirty project.
- Implementar `codegrove remove-project`.
- Implementar `codegrove remove`.
- Preservar segunda confirmacao para conteudo restante no workspace.

Verificacao:

```sh
go test ./...
```

A verificacao manual deve incluir:

- Remocao de clean worktree.
- Dirty worktree bloqueado.
- Clone Git normal tratado como conteudo restante.
- Workspace fora do root bloqueado.
- Validacao de filho direto.

### Fase 11: Fallback Interativo Built-in

Status: concluida.

Tarefas:

- Implementar selector built-in numerado.
- Manter `fzf` como prioridade quando configurado e disponivel.
- Permitir `interactive.selector: builtin`.
- Atualizar comandos para usar o selector configurado.

Verificacao:

```sh
go test ./...
```

## Estrategia De Testes

Testes unitarios:

- Defaults e validacao de config.
- Expansao de path com `~`.
- Sanitizacao de nome de workspace.
- Template de branch name.
- Leitura e escrita de metadata.
- Checagens de path containment.
- Renderizacao de templates de hooks.
- Condition matching de bootstrap.

Testes de integracao com diretorios temporarios:

- Discovery de repositorios Git.
- Criacao de worktrees a partir de repositorios temporarios.
- Remocao de clean worktrees.
- Bloqueio de dirty worktrees.
- Copy rules de bootstrap.

Evitar testes que toquem:

- `~/Development/workspaces` real.
- Repositorios reais de projeto.
- Diretorios reais de notes.
- Sessoes reais de tmux.

## Estrategia De Migracao Dos Scripts Shell

Manter os scripts atuais funcionando enquanto o CodeGrove e desenvolvido.

Caminho sugerido:

1. Implementar `list`, `discover` e `config` primeiro.
2. Implementar `create` em paralelo ao `workspace-create` existente.
3. Usar compatibilidade com `.workspace/config.json` para permitir convivencia entre scripts e CLI.
4. Mover comportamento de tmux para hooks que chamam os scripts tmux atuais.
5. Substituir uso dos shell scripts comando por comando apos verificacao manual.

## Decisoes Em Aberto

Nao ha decisoes abertas bloqueantes neste momento.

Qualquer ambiguidade futura deve ser apresentada ao operador como uma decisao individual antes da implementacao.

## Criterios De Conclusao

Este plano estara concluido quando:

- O project skeleton em Go existir.
- O `AGENTS.md` raiz existir em portugues.
- Os guias em `.agents/` existirem em portugues.
- As docs principais existirem em `docs/` em portugues.
- O carregamento de config e os comandos `init/config` existirem.
- Os comandos `list` e `discover` funcionarem.
- O `menu` abrir usando o selector configurado, com fallback built-in sem `fzf`.
- `create`, `open`, `add`, `bootstrap`, `remove-project` e `remove` estiverem implementados com testes.
- A integracao tmux funcionar somente por hooks.
- Os scripts shell existentes puderem continuar disponiveis durante a migracao.
