# Padrões de projeto da E1

[Diagrama geral](diagrama-classes.md) · [Execução e testes](../README.md)

Os diagramas representam structs, interfaces e funções de pacote do Go. As caixas marcadas como pacote agrupam funções e variáveis declaradas fora de structs. As setas tracejadas com triângulo indicam implementação de interface.

## Singleton — RF03

### Problema e participantes

Se cada canal mantivesse seu próprio contador, balcão e aplicativo poderiam gerar o mesmo identificador. O pacote [gerador](../internal/idPedido/gerador.go) mantém uma sequência compartilhada pelos pedidos da execução.

- O tipo privado `gerador` guarda `ultimoID` e o mutex. A variável privada `instancia` é inicializada uma vez pelo Go, antes do `main`.
- A função pública `Proximo()` delega ao método privado `instancia.proximo()`. O [main](../main.go) passa a função como argumento para os criadores.
- [NovoPedido](../internal/dominio/pedido.go) recebe `proximoID func() string` e chama a função depois de validar os itens e a presença do gerador.

### Adaptação e concorrência

Na forma clássica em Java, o construtor privado restringe a criação e um campo estático guarda a instância. Em Go, o tipo e a variável começam com minúscula e o pacote não exporta construtor. A inicialização é antecipada. A adaptação de `getInstance()` expõe a operação `Proximo()` e mantém a referência dentro do pacote. O cliente recebe o ID, sem acesso ao contador.

A inicialização única resolve a criação da instância. O método `proximo()` usa `sync.Mutex` para proteger o incremento e a cópia do número atribuído. Depois de liberar o mutex, formata a cópia local com `PED-%06d`. O [teste concorrente](../tests/id_pedido_test.go) confere a sequência produzida por 100 chamadas, independentemente da ordem de conclusão.

```mermaid
classDiagram
    class PacoteGerador {
        <<package>>
        -gerador instancia
        +Proximo() string
    }
    class gerador {
        -uint64 ultimoID
        -Mutex mu
        -proximo() string
    }
    class Principal {
        <<package>>
        +main()
    }
    class CriadorPedido {
        <<interface>>
        +CriarPedido()
    }
    Principal ..> PacoteGerador : referencia Proximo
    Principal ..> CriadorPedido : passa a funcao
    PacoteGerador "1" *-- "1" gerador : instancia privada
```

### Riscos e alternativa descartada

O estado global pode tornar testes dependentes da ordem de execução. Uma chamada direta a `gerador.Proximo()` dentro do domínio também esconderia a dependência. Ao receber a função explicitamente, o domínio permite que os [testes dos criadores](../tests/criadores_test.go) forneçam IDs controlados e contem as chamadas. O contador reinicia com o processo. A garantia de unicidade vale dentro de uma execução em memória.

Descartei criar um gerador por canal porque cada contador começaria em zero e a plataforma poderia registrar IDs repetidos.

## Factory Method — RF04

### Problema e participantes

O mesmo roteiro precisa criar pedidos com regras diferentes. O [main](../main.go) escolhe um criador para cada exemplo e chama `CriarPedido` pela interface. O método concreto decide se a criação pode prosseguir e quais características o pedido recebe.

| Participante | Decisão |
|---|---|
| [CriadorPedido e DadosPedido](../internal/dominio/criador_pedido.go) | Definem a operação comum e a entrada com itens, nome e endereço. |
| [CriadorBalcao](../internal/dominio/criador_balcao.go) | Define retirada mesmo quando recebe um endereço. |
| [CriadorAplicativo](../internal/dominio/criador_aplicativo.go) | Recusa subtotal inferior a R$ 20,00 antes de gerar o ID. |
| [CriadorTelefone](../internal/dominio/criador_telefone.go) | Exige endereço, define entrega e calcula a taxa de atendimento de 5%. |
| [Pedido e NovoPedido](../internal/dominio/pedido.go) | Representam o produto e a construção comum, incluindo a validação dos itens e a atribuição do ID. |

O enunciado cita retirada no balcão e taxa por telefone como exemplos. O mínimo do aplicativo, o percentual e a exigência de endereço são decisões do projeto. Em Go, a assinatura comum permite trocar o criador sem herança. Todos retornam o mesmo tipo `Pedido`. A variação está nas regras de construção de cada canal.

```mermaid
classDiagram
    class CriadorPedido {
        <<interface>>
        +CriarPedido(dados, proximoID) Pedido
    }
    class DadosPedido {
        +NomeCliente
        +Itens
        +Endereco
    }
    class Pedido {
        +Modalidade
        +TaxaAtendimento
        +Subtotal()
        +Total()
    }
    CriadorPedido <|.. CriadorBalcao
    CriadorPedido <|.. CriadorAplicativo
    CriadorPedido <|.. CriadorTelefone
    CriadorPedido ..> DadosPedido : recebe
    CriadorBalcao ..> Pedido : retirada
    CriadorAplicativo ..> Pedido : minimo de 20 reais
    CriadorTelefone ..> Pedido : entrega e taxa
```

O diagrama simplifica o retorno. No código, `CriarPedido` devolve `(Pedido, error)`. A recusa por falta de endereço no roteiro ocorre antes de `NovoPedido`, por isso o próximo pedido válido recebe `PED-000003`.

### Alternativa descartada

Um único construtor com `switch` sobre o canal concentraria as validações e taxas no mesmo ponto. Com um criador por canal, alterar o mínimo do aplicativo exige editar apenas o criador responsável pela regra.

## Abstract Factory — RF05

### Problema e participantes

O pagamento precisa combinar o antifraude, o processador e o comprovante do mesmo provedor. Misturar componentes poderia produzir um comprovante do PagSeguro para uma autorização do PagFácil.

- O [main](../main.go) escolhe a fábrica da demonstração e monta uma `Solicitacao` com o ID e o total em centavos.
- [Fabrica e Pagar](../internal/pagamento/fabrica.go) definem o contrato da família e seu cliente. `Pagar` pede à mesma fábrica um `ValidadorAntifraude`, um `Processador` e um `GeradorComprovante`. Um erro na validação ou no processamento interrompe o fluxo antes da emissão.
- [PagFacilFactory](../internal/pagamento/pagfacil.go) cria `antifraudePagFacil`, `processadorPagFacil` e `comprovantePagFacil`. Exige ID e valor positivo. A autorização começa com `PF-`.
- [PagSeguroFactory](../internal/pagamento/pagSeguro.go) cria `antifraudePagSeguro`, `processadorPagSeguro` e `comprovantePagSeguro`. Exige ID e pelo menos R$ 10,00. A autorização começa com `PS-`.

Os dois provedores são simulados. Cada fábrica concreta decide a família nos três métodos de criação. As associações entre canal e provedor no roteiro são exemplos. Os [testes de pagamento](../tests/pagamento_test.go) verificam comprovantes e recusas, inclusive o limite de R$ 10,00.

```mermaid
classDiagram
    class Fabrica {
        <<interface>>
        +CriarValidadorAntifraude() ValidadorAntifraude
        +CriarProcessador() Processador
        +CriarGeradorComprovante() GeradorComprovante
    }
    class ValidadorAntifraude {
        <<interface>>
        +Validar()
    }
    class Processador {
        <<interface>>
        +Processar()
    }
    class GeradorComprovante {
        <<interface>>
        +Gerar()
    }
    Fabrica <|.. PagFacilFactory
    Fabrica <|.. PagSeguroFactory
    PagFacilFactory ..> antifraudePagFacil : cria
    PagFacilFactory ..> processadorPagFacil : cria
    PagFacilFactory ..> comprovantePagFacil : cria
    PagSeguroFactory ..> antifraudePagSeguro : cria
    PagSeguroFactory ..> processadorPagSeguro : cria
    PagSeguroFactory ..> comprovantePagSeguro : cria
    ValidadorAntifraude <|.. antifraudePagFacil
    ValidadorAntifraude <|.. antifraudePagSeguro
    Processador <|.. processadorPagFacil
    Processador <|.. processadorPagSeguro
    GeradorComprovante <|.. comprovantePagFacil
    GeradorComprovante <|.. comprovantePagSeguro
```

### Alternativa descartada

Passar os três componentes separadamente para `Pagar` deixaria cada chamada responsável por combinar os provedores corretamente. Ao receber uma fábrica, o fluxo centraliza a escolha da família e permite reutilizar a mesma sequência de operações com outro provedor.
