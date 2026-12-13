# RangoJá — Entrega 1

Projeto de Padrões de Projeto da UDESC CEAVI desenvolvido por **Kaike Buerger Blanck**. A aplicação de console cria pedidos e simula pagamentos.

## Instalação e execução

1. Instale o [Go (Golang)](https://go.dev/dl/) na máquina. O projeto usa apenas a biblioteca padrão.
2. Abra um novo terminal na raiz do projeto, a pasta que contém `main.go` e `go.mod`.
3. Confira a instalação e execute a demonstração.

```powershell
go version
go run .
```

O comando `go run .` compila e executa o [main](main.go). Também é possível usar `go run main.go`. Para gerar um executável no Windows e rodá-lo separadamente, use os comandos abaixo.

```powershell
go build -o rangoja.exe .
.\rangoja.exe
```

## O que observar no console

O roteiro é automático. O programa cadastra Pizza e Café no Restaurante do Natan (RF01), soma os itens de cada pedido (RF02) e mostra as configurações e os IDs da plataforma (RF03). Em seguida, demonstra os canais de venda (RF04) e os provedores simulados (RF05).

| Cliente e canal | Resultado esperado | Pagamento demonstrado |
|---|---|---|
| João, balcão | PED-000001, retirada, R$ 22,40 | PagFácil |
| Maria, aplicativo | PED-000002, subtotal acima do mínimo de R$ 20,00 | PagSeguro |
| Pedro, telefone | Recusa por falta de endereço, sem consumir ID | Pedido recusado |
| Ana, telefone | PED-000003, entrega, R$ 22,40 mais R$ 1,12 de atendimento | O roteiro termina no registro desse pedido |

Os valores são escolhas da simulação. A configuração da plataforma guarda taxa de serviço de 5% e raio de 8 km. O roteiro exibe esses parâmetros. A cobrança de 5% no pedido da Ana vem da regra de atendimento do telefone. O total atual soma apenas os itens e a taxa de atendimento.

## Testes

Na raiz do projeto, execute a suíte completa. A opção `-v` mostra os nomes dos casos e `-count=1` força uma nova execução.

```powershell
go test -v -count=1 ./...
```

Para executar um teste isoladamente, escolha uma linha do bloco abaixo. Os marcadores `^` e `$` delimitam o nome exato do teste.

```powershell
go test -v ./tests -run '^TestCriadoresAceitamPedidosValidos$'
go test -v ./tests -run '^TestCriadoresRecusamPedidosInvalidosSemGerarID$'
go test -v ./tests -run '^TestCriadorPropagaErrosDoGeradorDeID$'
go test -v ./tests -run '^TestGeradorCompartilhaSequenciaEmChamadasConcorrentes$'
go test -v ./tests -run '^TestPagamentoPagFacil$'
go test -v ./tests -run '^TestPagamentoPagSeguro$'
```

Para selecionar um único cenário, acrescente o nome do subteste após a barra. O Go substitui os espaços do nome por sublinhados. Este exemplo verifica se o PagSeguro recusa R$ 9,99 sem emitir comprovante.

```powershell
go test -v ./tests -run '^TestPagamentoPagSeguro$/^abaixo_do_mínimo$'
```

Confira se o cenário aparece em `RUN` e termina com `PASS`. A mensagem `no tests to run` indica que o filtro não encontrou o caso. Os testes ficam em [tests/](tests/).

## Decisões de implementação

Com autorização do professor, usei Go. A entrada fica em `main.go` e os pacotes da aplicação em `internal/`, adaptando a estrutura Java do enunciado. As interfaces de Go permitem escolher o criador ou a fábrica pelos métodos que cada tipo implementa.

No domínio, usei `float64`, equivalente ao `double` de Java, pela simplicidade dos cálculos da demonstração. A representação binária pode introduzir pequenas diferenças em valores decimais. O telefone arredonda a taxa ao centavo com `math.Round` e o `main` arredonda o total ao convertê-lo para `int64` em centavos antes do pagamento. Essa conversão preserva centavos inteiros no processamento, mas os cálculos anteriores continuam sujeitos à precisão de ponto flutuante.

Consulte os [três padrões e suas alternativas](docs/padroes.md) e o [diagrama geral de classes](docs/diagrama-classes.md).

## Uso de IA

O uso de IA foi para organizar tarefas, estudar a adaptação dos padrões de Java para Go e revisar o código. A ferramenta também ajudou a reorganizar arquivos, implementar partes do gerador de IDs, da criação de pedidos e do pagamento simulado. Seu uso foi mais forte e presente na hora escrever e executar testes e preparar a documentação e os diagramas.
