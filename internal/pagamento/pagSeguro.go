package pagamento

import (
	"errors"
	"fmt"
	"strings"
)

type PagSeguroFactory struct{}

func (PagSeguroFactory) CriarProcessador() Processador {
	return processadorPagSeguro{}
}

func (PagSeguroFactory) CriarGeradorComprovante() GeradorComprovante {
	return comprovantePagSeguro{}
}

func (PagSeguroFactory) CriarValidadorAntifraude() ValidadorAntifraude {
	return antifraudePagSeguro{}
}

type processadorPagSeguro struct{}

func (processadorPagSeguro) Processar(s Solicitacao) (string, error) {
	return "PS-" + s.PedidoID, nil
}

type comprovantePagSeguro struct{}

func (comprovantePagSeguro) Gerar(s Solicitacao, autorizacao string) string {
	return fmt.Sprintf("PagSeguro (simulação) | Pedido: %s | Valor: %d centavos | Autorização: %s",
		s.PedidoID, s.ValorCentavos, autorizacao)
}

type antifraudePagSeguro struct{}

func (antifraudePagSeguro) Validar(s Solicitacao) error {
	if strings.TrimSpace(s.PedidoID) == "" {
		return errors.New("PagSeguro: o ID do pedido é obrigatório")
	}
	if s.ValorCentavos < 1000 {
		return fmt.Errorf("PagSeguro: valor mínimo de pagamento é de R$ 10,00 (1000 centavos), mas foi solicitado %d centavos", s.ValorCentavos)
	}
	return nil
}
