# Padrões de projeto da E1

Preencher cada seção a partir da implementação final. Os campos abaixo são um roteiro de documentação.

## Singleton

- **Problema do domínio** — Descrever o que precisa ter uma única instância.
- **Participantes** — Identificar tipos, funções e respectivos caminhos no código.
- **Diagrama de classes** — Incluir o diagrama do padrão.
- **Alternativa descartada** — Explicar qual solução foi considerada e por que foi descartada.
- **Instância e concorrência** — Explicar como a instância é inicializada e como o estado compartilhado é protegido. Se o Singleton gerar IDs, tratar a atualização do contador separadamente.
- **Riscos e dependências escondidas** — Discutir os custos do estado global e mostrar onde as dependências ficam explícitas.

## Factory Method

- **Problema do domínio** — Descrever o que muda na criação do pedido por canal.
- **Participantes** — Identificar criadores, produtos e respectivos caminhos no código.
- **Decisão de criação** — Apontar onde o criador de cada canal decide como construir o pedido.
- **Diagrama de classes** — Incluir o diagrama do padrão.
- **Alternativa descartada** — Explicar qual solução foi considerada e por que foi descartada.

## Abstract Factory

- **Problema do domínio** — Descrever por que processador, comprovante e antifraude precisam pertencer ao mesmo provedor.
- **Participantes** — Identificar fábricas, produtos e respectivos caminhos no código.
- **Diagrama de classes** — Incluir o diagrama do padrão.
- **Alternativa descartada** — Explicar qual solução foi considerada e por que foi descartada.
