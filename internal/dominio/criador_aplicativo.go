package dominio

import "errors"

type CriadorAplicativo struct{}

func (CriadorAplicativo) CriarPedido(dados DadosPedido, proximoID func() string) (Pedido, error) {

	valor := 0.0

	for _, item := range dados.Itens {
		valor += item.Preco
	}

	if valor < 20.0 {
		return Pedido{}, errors.New("o valor mínimo para pedidos pelo aplicativo é de R$ 20,00")
	}

	pedido, err := NovoPedido("Pedido pelo aplicativo", "", dados, proximoID)
	if err != nil {
		return Pedido{}, err
	}
	pedido.Modalidade = "aplicativo"
	pedido.NomeCliente = dados.NomeCliente
	return pedido, nil
}
