# Diagrama geral de classes — RangoJá E1

O roteiro em `main.go` configura a plataforma, seleciona um criador por canal, registra o pedido e escolhe o provedor nos exemplos de pagamento. O diagrama mostra as principais structs e interfaces. As caixas marcadas como pacote representam funções e variáveis de pacote em Go.

```mermaid
classDiagram
    direction TB
    class Principal {
        <<package>>
        +main()
    }
    class ConfiguracaoPlataforma {
        +float64 TaxaServicoPercentual
        +float64 RaioMaximoEntregaKm
    }
    class Restaurante {
        +string Nome
        +AdicionarAoCardapio()
        +AdicionarPedido()
        +ListarCardapio()
    }
    class ItemCardapio {
        +string Nome
        +string Descricao
        +float64 Preco
        +string Categoria
        +int TempoPreparoMin
    }
    class Pedido {
        -string id
        +string Nome
        +string Descricao
        +string NomeCliente
        +string Modalidade
        +string Endereco
        +float64 TaxaAtendimento
        +ID() string
        +Subtotal() float64
        +Total() float64
    }
    class DadosPedido {
        +string NomeCliente
        +Itens
        +string Endereco
    }
    class CriadorPedido {
        <<interface>>
        +CriarPedido(dados, proximoID)
    }
    class PacoteGerador {
        <<package>>
        +Proximo() string
    }
    class gerador {
        -Mutex mu
        -uint64 ultimoID
        -proximo() string
    }
    Principal ..> ConfiguracaoPlataforma : configura
    Principal ..> Restaurante : cadastra e registra
    Restaurante "1" o-- "0..*" ItemCardapio : cardapio
    Restaurante "1" o-- "0..*" Pedido : pedidos
    Pedido "1" --> "1..*" ItemCardapio : itens
    Principal ..> PacoteGerador : obtem funcao
    PacoteGerador "1" *-- "1" gerador : instancia
    Principal ..> CriadorPedido : passa dados e Proximo
    CriadorPedido ..> DadosPedido : recebe
    DadosPedido --> ItemCardapio : itens
    CriadorPedido <|.. CriadorBalcao
    CriadorPedido <|.. CriadorAplicativo
    CriadorPedido <|.. CriadorTelefone
    CriadorPedido ..> Pedido : cria
    class Solicitacao {
        +string PedidoID
        +int64 ValorCentavos
    }
    class PacotePagamento {
        <<package>>
        +Pagar(fabrica, solicitacao)
    }
    class Fabrica {
        <<interface>>
        +CriarValidadorAntifraude()
        +CriarProcessador()
        +CriarGeradorComprovante()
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
    Principal ..> Solicitacao : copia ID e total do pedido
    Principal ..> PacotePagamento : solicita pagamento
    PacotePagamento ..> Solicitacao : recebe
    PacotePagamento ..> Fabrica : solicita componentes
    Fabrica <|.. PagFacilFactory
    Fabrica <|.. PagSeguroFactory
    Fabrica ..> ValidadorAntifraude : cria
    Fabrica ..> Processador : cria
    Fabrica ..> GeradorComprovante : cria
```

O [detalhamento dos padrões](padroes.md) mostra os produtos concretos de cada provedor. A ligação entre `Pedido` e `Solicitacao` ocorre no [main](../main.go), que converte o valor para centavos. O pacote de pagamento recebe os dados necessários sem importar o domínio.
