package tests

import (
	"math"
	"strings"
	"testing"

	"rangoja/internal/dominio"
)

func TestCriadoresAceitamPedidosValidos(t *testing.T) {
	itens := []dominio.ItemCardapio{{Nome: "Pizza", Preco: 15.90}, {Nome: "Café", Preco: 6.50}}
	const endereco = "Rua das Flores, 120"
	for _, caso := range []struct {
		nome                  string
		criador               dominio.CriadorPedido
		dados                 dominio.DadosPedido
		modalidade, endereco  string
		subtotal, taxa, total float64
	}{
		{"balcão sem endereço", dominio.CriadorBalcao{}, dominio.DadosPedido{Itens: itens, NomeCliente: "João"}, "retirada", "", 22.40, 0, 22.40},
		{"balcão permanece retirada com endereço informado", dominio.CriadorBalcao{}, dominio.DadosPedido{Itens: itens, Endereco: endereco}, "retirada", "", 22.40, 0, 22.40},
		{"aplicativo acima do mínimo", dominio.CriadorAplicativo{}, dominio.DadosPedido{Itens: itens, NomeCliente: "Maria"}, "aplicativo", "", 22.40, 0, 22.40},
		{"aplicativo no mínimo", dominio.CriadorAplicativo{}, dominio.DadosPedido{Itens: []dominio.ItemCardapio{{Preco: 20}}}, "aplicativo", "", 20, 0, 20},
		{"telefone com endereço", dominio.CriadorTelefone{}, dominio.DadosPedido{Itens: itens, Endereco: " " + endereco + " ", NomeCliente: "Ana"}, "entrega", endereco, 22.40, 1.12, 23.52},
	} {
		t.Run(caso.nome, func(t *testing.T) {
			chamadas := 0
			pedido, err := caso.criador.CriarPedido(caso.dados, func() string {
				chamadas++
				return "PED-000001"
			})
			if err != nil {
				t.Fatalf("pedido válido recusado: %v", err)
			}
			if pedido.NomeCliente != caso.dados.NomeCliente {
				t.Errorf("nome do cliente = %q, esperado %q", pedido.NomeCliente, caso.dados.NomeCliente)
			}
			if pedido.ID() != "PED-000001" || chamadas != 1 {
				t.Errorf("ID = %q, chamadas ao gerador = %d", pedido.ID(), chamadas)
			}
			if pedido.Modalidade != caso.modalidade || pedido.Endereco != caso.endereco {
				t.Errorf("modalidade e endereço = %q, %q; esperados %q, %q", pedido.Modalidade, pedido.Endereco, caso.modalidade, caso.endereco)
			}
			for _, valor := range []struct {
				nome             string
				obtido, esperado float64
			}{
				{"subtotal", pedido.Subtotal(), caso.subtotal},
				{"taxa", pedido.TaxaAtendimento, caso.taxa},
				{"total", pedido.Total(), caso.total},
			} {
				if !(math.Abs(valor.obtido-valor.esperado) < 1e-9) {
					t.Errorf("%s = %.2f, esperado %.2f", valor.nome, valor.obtido, valor.esperado)
				}
			}
			var restaurante dominio.Restaurante
			if err := restaurante.AdicionarPedido(pedido); err != nil {
				t.Errorf("registro do pedido válido falhou: %v", err)
			}
		})
	}
}

func TestCriadoresRecusamPedidosInvalidosSemGerarID(t *testing.T) {
	itens := []dominio.ItemCardapio{{Nome: "Pizza", Preco: 15.90}}
	for _, caso := range []struct {
		nome     string
		criador  dominio.CriadorPedido
		dados    dominio.DadosPedido
		mensagem string
	}{
		{"balcão vazio", dominio.CriadorBalcao{}, dominio.DadosPedido{}, "pelo menos um item"},
		{"aplicativo vazio", dominio.CriadorAplicativo{}, dominio.DadosPedido{}, "valor mínimo"},
		{"aplicativo abaixo do mínimo", dominio.CriadorAplicativo{}, dominio.DadosPedido{Itens: itens}, "valor mínimo"},
		{"telefone vazio", dominio.CriadorTelefone{}, dominio.DadosPedido{Endereco: "Rua das Flores, 120"}, "pelo menos um item"},
		{"telefone sem endereço", dominio.CriadorTelefone{}, dominio.DadosPedido{Itens: itens}, "endereço é obrigatório"},
		{"telefone com endereço só de espaços", dominio.CriadorTelefone{}, dominio.DadosPedido{Itens: itens, Endereco: "   "}, "endereço é obrigatório"},
	} {
		t.Run(caso.nome, func(t *testing.T) {
			pedido, err := caso.criador.CriarPedido(caso.dados, func() string {
				t.Fatal("pedido inválido chamou o gerador de IDs")
				return ""
			})
			if err == nil || !strings.Contains(err.Error(), caso.mensagem) {
				t.Fatalf("erro = %v, esperado trecho %q", err, caso.mensagem)
			}
			if pedido.ID() != "" {
				t.Errorf("pedido recusado recebeu o ID %q", pedido.ID())
			}
		})
	}
}

func TestCriadorPropagaErrosDoGeradorDeID(t *testing.T) {
	dados := dominio.DadosPedido{Itens: []dominio.ItemCardapio{{Preco: 20}}}
	criador := dominio.CriadorBalcao{}
	t.Run("gerador ausente", func(t *testing.T) {
		_, err := criador.CriarPedido(dados, nil)
		if err == nil || !strings.Contains(err.Error(), "gerador de IDs é obrigatório") {
			t.Fatalf("esperava recusa por falta de gerador, recebi %v", err)
		}
	})
	t.Run("ID vazio", func(t *testing.T) {
		_, err := criador.CriarPedido(dados, func() string { return "" })
		if err == nil || !strings.Contains(err.Error(), "ID vazio") {
			t.Fatalf("esperava recusa por ID vazio, recebi %v", err)
		}
	})
}
