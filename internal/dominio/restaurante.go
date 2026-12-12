package dominio

import (
	"errors"
	"fmt"
)

type Restaurante struct {
	Nome     string
	pedidos  []Pedido
	cardapio []ItemCardapio
}

func (r *Restaurante) AdicionarAoCardapio(p ItemCardapio) {
	r.cardapio = append(r.cardapio, p)
}

func (r *Restaurante) AdicionarPedido(p Pedido) error {
	if len(p.Itens) == 0 {
		return errors.New("o pedido precisa ter pelo menos um item")
	}
	if p.ID() == "" {
		return errors.New("o pedido precisa ter um ID")
	}

	r.pedidos = append(r.pedidos, p)
	return nil
}

func (r *Restaurante) ListarCardapio() {
	if len(r.cardapio) == 0 {
		fmt.Println("Nenhum item no cardápio.")
		return
	}
	for i, p := range r.cardapio {
		fmt.Printf("Item %d: %s - %s - R$ %.2f - %s - %d minutos\n", i+1, p.Nome, p.Descricao, p.Preco, p.Categoria, p.TempoPreparoMin)
	}
}
