package dominio

type CriadorBalcao struct{}

func (CriadorBalcao) CriarPedido(dados DadosPedido, proximoID func() string) (Pedido, error) {
	pedido, err := NovoPedido("Pedido de balcão", "", dados, proximoID)
	if err != nil {
		return Pedido{}, err
	}

	pedido.Modalidade = "retirada"
	return pedido, nil
}
