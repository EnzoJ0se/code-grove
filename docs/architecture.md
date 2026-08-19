# Arquitetura

O CodeGrove usa uma arquitetura simples em camadas:

```text
CLI layer -> app services -> domain packages -> infrastructure wrappers
```

## Pacotes

- `cmd/codegrove`: entrypoint do binario.
- `internal/app`: composicao da aplicacao, comandos Cobra e orquestracao de use cases.
- `internal/config`: carregamento da config global, defaults e expansao de paths.
- `internal/discovery`: descoberta de repositorios Git nos search roots.
- `internal/hooks`: execucao de callbacks configuraveis.
- `internal/interactive`: interface para prompts, select e multiselect.
- `internal/metadata`: metadata por workspace em `.workspace/config.json`.
- `internal/run`: execucao de comandos externos.
- `internal/safety`: validacoes de seguranca.
- `internal/workspace`: listagem e resolucao de workspaces.

## Regras

- O core nao conhece tmux.
- O core nao conhece opencode.
- O core nao conhece editor especifico.
- Integracoes externas entram por hooks.
- `git` e chamado como executavel externo.
- Pacotes em `internal/` nao formam API publica.
- Acoes maiores devem ficar em arquivos proprios, como `internal/app/create.go` e `internal/workspace/create.go`.
- `root.go` deve concentrar wiring geral, nao implementacao detalhada de comandos.
- `workspace.go` deve concentrar tipos e helpers gerais, nao fluxos completos de create/add/remove.
