# Plano De Alias Curto Do Comando

Status: concluido
Criado em: 2026-08-19
Concluido em: 2026-08-19
Responsavel: operador

## Objetivo

Permitir executar o CodeGrove por um comando curto alternativo ao binario principal `codegrove`, mantendo o binario atual como nome oficial.

Alias escolhido:

- `cg`

## Resultado

- `make install` instala `~/.local/bin/codegrove` e cria `~/.local/bin/cg` como symlink para o binario instalado.
- `make install` recusa sobrescrever `cg` quando o path ja existe e nao e symlink gerenciado pelo CodeGrove.
- `make uninstall` remove `cg` somente quando ele e symlink apontando para o `codegrove` instalado.
- `make uninstall` preserva um path `cg` que nao pertence ao CodeGrove.
- A documentacao de build e instalacao registra o alias curto.
- O help continua exibindo `Usage: codegrove`, mesmo quando chamado via `cg`, por decisao de manter a mudanca minima nesta etapa.

## Implementacao

- Adicionadas variaveis `ALIAS` e `ALIAS_PATH` ao `Makefile`.
- Adicionada checagem antes da copia do binario para evitar instalacao parcial quando `cg` ja existe e nao pertence ao CodeGrove.
- Adicionada criacao segura de symlink em `make install`.
- Adicionada remocao segura do symlink em `make uninstall`.
- Atualizado `docs/commands.md` com `cg` como alias local criado por `make install`.

## Validacao

Executado com sucesso:

```sh
make test
make build
make install
cg --help
codegrove --help
```

Validado em diretorio temporario:

- `make install` falha quando `cg` ja existe e nao e symlink para `codegrove`.
- Em caso de conflito de `cg`, `make install` nao copia `codegrove` no destino temporario.
- `make install` cria `cg` apontando para `codegrove` quando nao ha conflito.
- `make uninstall` remove `cg` quando ele aponta para `codegrove`.
- `make uninstall` preserva `cg` quando ele nao pertence ao CodeGrove.

Observacao: `make uninstall` nao foi executado no ambiente real para preservar a instalacao local concluida por `make install`.

## Criterios De Conclusao

- `make install` instala `codegrove` e cria `cg` apontando para o mesmo binario.
- `make install` nao sobrescreve `cg` quando ele ja existe e nao pertence ao CodeGrove.
- `make uninstall` remove `codegrove` e remove `cg` somente quando ele aponta para o binario instalado.
- `cg --help` executa com sucesso apos instalacao.
- Documentacao descreve o alias curto.
- Testes e build continuam passando.
