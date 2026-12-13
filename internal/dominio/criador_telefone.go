package dominio

import (
	"errors"
	"math"
	"strings"
)

type CriadorTelefone struct{}

func (CriadorTelefone) CriarPedido(dados DadosPedido, proximoID func() string) (Pedido, error) {
	endereco := strings.TrimSpace(dados.Endereco)
	if endereco == "" {
		return Pedido{}, errors.New("o endereço é obrigatório para pedidos por telefone")
	}

	pedido, err := NovoPedido("Pedido por telefone", "", dados, proximoID)
	if err != nil {
		return Pedido{}, err
	}
	pedido.Modalidade = "entrega"
	pedido.Endereco = endereco

	const taxaTelefone = 0.05
	pedido.TaxaAtendimento = math.Round(pedido.Subtotal()*taxaTelefone*100) / 100

	return pedido, nil
}
