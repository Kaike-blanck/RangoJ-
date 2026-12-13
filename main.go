package main

import (
	"fmt"
	"math"

	"rangoja/internal/dominio"
	gerador "rangoja/internal/idPedido"
	"rangoja/internal/pagamento"
)

func main() {
	configuracao := dominio.ConfiguracaoPlataforma{
		TaxaServicoPercentual: 5,
		RaioMaximoEntregaKm:   8,
	}
	fmt.Printf("Configuração da plataforma | Taxa de serviço: %.0f%% | Raio máximo de entrega: %.0f km\n",
		configuracao.TaxaServicoPercentual, configuracao.RaioMaximoEntregaKm)

	pizza := dominio.ItemCardapio{
		Nome:            "Pizza",
		Descricao:       "Pizza clássica com molho de tomate, mussarela e manjericão.",
		Preco:           15.90,
		Categoria:       "Salgados",
		TempoPreparoMin: 20,
	}

	cafe := dominio.ItemCardapio{
		Nome:            "Café",
		Descricao:       "Café expresso feito com grãos selecionados.",
		Preco:           6.50,
		Categoria:       "Bebidas",
		TempoPreparoMin: 5,
	}

	restaurante1 := dominio.Restaurante{
		Nome: "Restaurante do Natan",
	}

	restaurante1.AdicionarAoCardapio(pizza)
	restaurante1.AdicionarAoCardapio(cafe)
	fmt.Printf("Cardápio de %s\n", restaurante1.Nome)
	restaurante1.ListarCardapio()

	itens := []dominio.ItemCardapio{pizza, cafe}
	exemplos := []struct {
		criador  dominio.CriadorPedido
		canal    string
		endereco string
		nome     string
	}{
		{criador: dominio.CriadorBalcao{}, canal: "balcão", nome: "João"},
		{criador: dominio.CriadorAplicativo{}, canal: "aplicativo", nome: "Maria"},
		{criador: dominio.CriadorTelefone{}, canal: "telefone", nome: "Pedro"},
		{criador: dominio.CriadorTelefone{}, canal: "telefone", endereco: "Rua das Flores, 120", nome: "Ana"},
	}
	for _, exemplo := range exemplos {
		dados := dominio.DadosPedido{Itens: itens, Endereco: exemplo.endereco, NomeCliente: exemplo.nome}
		pedido, err := exemplo.criador.CriarPedido(dados, gerador.Proximo)
		if err != nil {
			fmt.Printf("Pedido recusado (%s): %v\n", exemplo.canal, err)
			continue
		}
		if err := restaurante1.AdicionarPedido(pedido); err != nil {
			fmt.Printf("Pedido recusado (%s): %v\n", exemplo.canal, err)
			continue
		}
		fmt.Printf("%s (%s), modalidade %s | Subtotal: R$ %.2f | Taxa de atendimento: R$ %.2f | Total: R$ %.2f | Cliente: %s\n",
			pedido.Nome, pedido.ID(), pedido.Modalidade, pedido.Subtotal(), pedido.TaxaAtendimento, pedido.Total(), pedido.NomeCliente)
		if pedido.Endereco != "" {
			fmt.Printf("Endereço de entrega: %s\n", pedido.Endereco)
		}
		if exemplo.canal == "balcão" {
			comprovante, err := pagamento.Pagar(pagamento.PagFacilFactory{}, pagamento.Solicitacao{
				PedidoID:      pedido.ID(),
				ValorCentavos: int64(math.Round(pedido.Total() * 100)),
			})
			if err != nil {
				fmt.Printf("Pagamento recusado: %v\n", err)
				continue
			}
			fmt.Println(comprovante)
		}

		if exemplo.canal == "aplicativo" {
			comprovante, err := pagamento.Pagar(pagamento.PagSeguroFactory{}, pagamento.Solicitacao{
				PedidoID:      pedido.ID(),
				ValorCentavos: int64(math.Round(pedido.Total() * 100)),
			})
			if err != nil {
				fmt.Printf("Pagamento recusado: %v\n", err)
				continue
			}
			fmt.Println(comprovante)
		}
	}
}
