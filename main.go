package main

import (
	"fmt"

	"rangoja/internal/dominio"
	gerador "rangoja/internal/idPedido"
)

func main() {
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
	}
}
