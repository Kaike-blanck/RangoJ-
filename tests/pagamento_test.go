package tests

import (
	"strings"
	"testing"

	"rangoja/internal/pagamento"
)

func TestPagamentoPagSeguro(t *testing.T) {
	fabrica := pagamento.PagSeguroFactory{}
	for _, caso := range []struct {
		nome         string
		solicitacao  pagamento.Solicitacao
		erroEsperado string
	}{
		{"abaixo do mínimo", pagamento.Solicitacao{PedidoID: "PED-000001", ValorCentavos: 999}, "valor mínimo"},
		{"no mínimo", pagamento.Solicitacao{PedidoID: "PED-000001", ValorCentavos: 1000}, ""},
		{"sem ID", pagamento.Solicitacao{ValorCentavos: 1000}, "ID do pedido é obrigatório"},
		{"ID em branco", pagamento.Solicitacao{PedidoID: "   ", ValorCentavos: 1000}, "ID do pedido é obrigatório"},
	} {
		t.Run(caso.nome, func(t *testing.T) {
			comprovante, err := pagamento.Pagar(fabrica, caso.solicitacao)
			if caso.erroEsperado != "" {
				if err == nil || !strings.Contains(err.Error(), caso.erroEsperado) || comprovante != "" {
					t.Fatalf("esperava erro com %q e nenhum comprovante, recebi %v e %q", caso.erroEsperado, err, comprovante)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, trecho := range []string{"PagSeguro", "1000 centavos", "PS-PED-000001"} {
				if !strings.Contains(comprovante, trecho) {
					t.Errorf("comprovante %q deveria conter %q", comprovante, trecho)
				}
			}
		})
	}
}

func TestPagamentoPagFacil(t *testing.T) {
	fabrica := pagamento.PagFacilFactory{}
	t.Run("comprovante do provedor", func(t *testing.T) {
		comprovante, err := pagamento.Pagar(fabrica, pagamento.Solicitacao{
			PedidoID: "PED-000001", ValorCentavos: 2240,
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, trecho := range []string{"PagFácil", "2240 centavos", "PF-PED-000001"} {
			if !strings.Contains(comprovante, trecho) {
				t.Errorf("comprovante %q deveria conter %q", comprovante, trecho)
			}
		}
	})
	t.Run("valor inválido sem comprovante", func(t *testing.T) {
		comprovante, err := pagamento.Pagar(fabrica, pagamento.Solicitacao{PedidoID: "PED-000001"})
		if err == nil || comprovante != "" {
			t.Fatalf("esperava erro sem comprovante, recebi %q e %v", comprovante, err)
		}
	})
}
