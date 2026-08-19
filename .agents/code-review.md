# Guia Para Agentes De Code Review

Use este guia ao revisar mudancas no CodeGrove.

## Prioridades De Review

- Riscos de perda de dados.
- Remocao de arquivos fora de `workspacesRoot`.
- Dirty worktree checks enfraquecidos ou ausentes.
- Uso inseguro de shell ou interpolacao de argumentos.
- Falta de confirmacao em acoes destrutivas.
- Acoplamento indevido de tmux ou scripts pessoais ao core.
- Incompatibilidade com `.workspace/config.json` existente.

## Resultado Esperado

Liste findings primeiro, ordenados por severidade, com referencias de arquivo e linha quando possivel.

Se nao encontrar problemas, declare isso explicitamente e mencione riscos residuais ou gaps de teste.
