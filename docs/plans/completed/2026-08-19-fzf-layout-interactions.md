# Plano De Melhorias Do Layout FZF

Status: concluido
Criado em: 2026-08-19
Concluido em: 2026-08-19
Responsavel: operador

## Objetivo

Melhorar a experiencia dos seletores interativos do CodeGrove quando `interactive.selector=fzf`, mantendo o fallback `builtin` simples e preservando a arquitetura atual baseada em `interactive.Prompter`.

As melhorias devem deixar os menus mais legiveis, reduzir ambiguidades de selecao e preparar o terreno para futuras interacoes mais ricas sem transformar o projeto em uma TUI completa.

## Resultado

- `FZFPrompter.Select` passou a usar layout com borda arredondada, layout reverso, informacao inline e altura de 60%.
- `FZFPrompter.MultiSelect` passou a usar layout com borda arredondada, layout reverso, informacao inline, altura de 80% e marcador ASCII.
- O `fzf` passou a receber linhas com indice interno e label visual, exibindo apenas o label via `--with-nth 2..`.
- A selecao retornada pelo `fzf` passou a ser decodificada pelo indice, evitando depender de `Option.Label` como chave unica.
- Labels enviados ao `fzf` normalizam tabs e quebras de linha apenas na representacao visual.
- O fallback `builtin` permaneceu compativel e sem alteracoes de comportamento.

## Escopo

- Melhorar os argumentos padrao usados pelo `fzf` em seletores simples e multiplos.
- Usar layouts diferentes para menus curtos e listas maiores, se isso puder ser feito sem aumentar demais a API interna.
- Trocar o mapeamento de selecao do `fzf` para identificador interno estavel, evitando depender de `Option.Label` como chave.
- Preservar compatibilidade com `interactive.Option{Label, Value}`.
- Manter `builtin` como fallback funcional e sem dependencia externa.
- Atualizar testes da camada `interactive` quando a mudanca for testavel sem executar `fzf` real.
- Atualizar documentacao relacionada se o comportamento visivel mudar.

## Fora De Escopo

- Criar uma TUI completa com Bubble Tea, Lip Gloss ou similar.
- Adicionar previews laterais executando comandos externos por projeto/workspace nesta etapa.
- Adicionar novas opcoes de configuracao de tema/layout antes de existir necessidade concreta.
- Alterar fluxos de negocio de `create`, `add`, `edit`, `remove`, `bootstrap` ou `info`.
- Mudar o fallback `builtin` alem de ajustes pequenos necessarios para manter consistencia.

## Proposta De Layout

Para `Select`:

```text
fzf --layout=reverse --border=rounded --height=60% --info=inline --prompt "<prompt> > " --pointer ">" --header "ENTER confirm | ESC cancel"
```

Para `MultiSelect`:

```text
fzf --multi --layout=reverse --border=rounded --height=80% --info=inline --prompt "<prompt> > " --pointer ">" --marker "*" --header "TAB mark | ENTER confirm | ESC cancel"
```

## Mapeamento De Opcoes

Hoje o `fzf` recebe apenas `Option.Label` e depois procura a opcao selecionada comparando o label retornado. Isso pode falhar quando dois labels forem iguais.

O plano e enviar linhas com indice interno e label, por exemplo:

```text
0\tbackend | /path/backend
1\tfrontend | /path/frontend
```

E chamar o `fzf` com:

```text
--delimiter \t --with-nth 2..
```

Assim o usuario ve apenas o label, mas o codigo recupera a opcao pelo indice retornado.

## Implementacao

- Centralizada a montagem dos argumentos do `fzf` no helper `fzfArgs`.
- Adicionado `fzfOptionLine` para codificar cada opcao com indice e label visual.
- Adicionado `fzfDisplayLabel` para normalizar tabs e quebras de linha na linha enviada ao `fzf`.
- Adicionados `fzfSelectionIndex` e `fzfSelectionIndexes` para decodificar selecoes pelo indice.
- Atualizados `FZFPrompter.Select` e `FZFPrompter.MultiSelect` para usar os helpers novos.
- Adicionados testes unitarios para layout, codificacao e decodificacao de selecoes.
- Nenhuma nova configuracao foi introduzida.

## Riscos E Cuidados

- `fzf` retorna erro quando o usuario cancela com ESC; o comportamento atual trata isso como retorno sem acao em alguns fluxos. A mudanca nao deve piorar esse comportamento.
- Labels podem conter tabs ou quebras de linha; se necessario, normalizar apenas a representacao enviada ao `fzf`, sem alterar `Option.Label` original.
- O uso de simbolos Unicode no marcador pode ser ruim em terminais com fonte/configuracao limitada; preferir ASCII se houver duvida.
- Nao acoplar a camada `interactive` a conceitos de workspace/projeto.

## Validacao

Executado com sucesso:

```sh
go test ./...
go run ./cmd/codegrove --help
go run ./cmd/codegrove create --help
go run ./cmd/codegrove add --help
go run ./cmd/codegrove edit --help
```

Tambem executado:

```sh
gofmt -w internal/interactive/interactive.go internal/interactive/interactive_test.go
```

Validacao manual com `fzf` real nao foi executada nesta sessao para evitar entrar em fluxo interativo. Ela permanece recomendada para conferir a aparencia final no terminal do operador.

Validar manualmente quando `fzf` estiver disponivel:

- Menu principal abre com borda e layout novo.
- Menu `edit` abre com borda e layout novo.
- Multi-select de projetos mostra lista legivel.
- Selecionar uma opcao funciona mesmo quando labels visualmente parecidos aparecem.
- ESC/cancelamento continua sem executar a acao.
- Fallback `builtin` continua funcionando com `interactive.selector=builtin`.

## Criterios De Conclusao

- `FZFPrompter.Select` e `FZFPrompter.MultiSelect` usam layout melhorado.
- O mapeamento da selecao do `fzf` nao depende mais de `Option.Label` como chave unica.
- O fallback `builtin` permanece inalterado ou compativel.
- Testes automatizados passam.
- Documentacao relevante e atualizada se houver mudanca de comportamento documentado.
