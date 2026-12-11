package dominio

type Pedido struct {
	Nome      string
	Descricao string
	Itens     []ItemCardapio
}

func (p *Pedido) Subtotal() float64 {
	total := 0.0
	for _, item := range p.Itens {
		total += item.Preco
	}
	return total
}
