package dominio

type DadosPedido struct {
	NomeCliente string
	Itens       []ItemCardapio
	Endereco    string
}

type CriadorPedido interface {
	CriarPedido(dados DadosPedido, proximoID func() string) (Pedido, error)
}
