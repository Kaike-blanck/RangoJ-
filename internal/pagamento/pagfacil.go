package pagamento

import (
	"errors"
	"fmt"
	"strings"
)

type PagFacilFactory struct{}

func (PagFacilFactory) CriarProcessador() Processador {
	return processadorPagFacil{}
}

func (PagFacilFactory) CriarGeradorComprovante() GeradorComprovante {
	return comprovantePagFacil{}
}

func (PagFacilFactory) CriarValidadorAntifraude() ValidadorAntifraude {
	return antifraudePagFacil{}
}

type processadorPagFacil struct{}

func (processadorPagFacil) Processar(s Solicitacao) (string, error) {
	return "PF-" + s.PedidoID, nil
}

type comprovantePagFacil struct{}

func (comprovantePagFacil) Gerar(s Solicitacao, autorizacao string) string {
	return fmt.Sprintf("PagFácil (simulação) | Pedido: %s | Valor: %d centavos | Autorização: %s",
		s.PedidoID, s.ValorCentavos, autorizacao)
}

type antifraudePagFacil struct{}

func (antifraudePagFacil) Validar(s Solicitacao) error {
	if strings.TrimSpace(s.PedidoID) == "" || s.ValorCentavos <= 0 {
		return errors.New("PagFácil: pagamento exige um ID de pedido e um valor positivo")
	}
	return nil
}
