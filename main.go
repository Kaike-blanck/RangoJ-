package main

import (
	"fmt"

	"rangoja/internal/dominio"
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

	if err := restaurante1.AdicionarPedido(dominio.Pedido{}); err != nil {
		fmt.Printf("Pedido recusado: %v\n", err)
	}

	pedido1 := dominio.Pedido{
		Nome:      "Pedido 1",
		Descricao: "Pedido de pizza e café.",
		Itens:     []dominio.ItemCardapio{pizza, cafe},
	}
	if err := restaurante1.AdicionarPedido(pedido1); err != nil {
		fmt.Printf("Pedido recusado: %v\n", err)
		return
	}
	fmt.Printf("%s registrado. Subtotal: R$ %.2f\n", pedido1.Nome, pedido1.Subtotal())
}
