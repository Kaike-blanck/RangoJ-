# RangoJá

Projeto de Padrões de Projeto.

## Integrantes

Kaike Buerger Blanck.

## Executar

Instale o Go na versão indicada no [go.mod](go.mod) ou posterior. Na raiz do projeto, execute:

```powershell
go run .
```

Você também pode executar `go run main.go` na raiz. O `main.go` importa o código de domínio de `internal/dominio`.

## Escopo da E1

- RF01: cadastrar restaurantes e itens de cardápio.
- RF02: criar pedidos com um ou mais itens e calcular o subtotal.
- RF03: manter as configurações da plataforma e gerar identificadores únicos de pedido.
- RF04: criar pedidos pelos canais aplicativo, balcão e telefone.
- RF05: pagar por provedores com famílias compatíveis de componentes.

## Decisões de implementação

O professor autorizou o uso de Go. A aplicação será demonstrada pelo `main` no console.


## Documentação

- [Padrões de projeto](docs/padroes.md)
- [Diagrama geral de classes](docs/diagrama-classes.md)

## Uso de IA

Usei o Codex como um organizador de tarefas e tutor, revendo o que foi feito e em certas situacoes como que eu poderia trazer o conceito do Java para as estruturas do Golang.
