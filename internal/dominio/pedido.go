package dominio

import "errors"

type Pedido struct {
	Nome            string
	Descricao       string
	Itens           []ItemCardapio
	Modalidade      string
	id              string
	TaxaAtendimento float64
	Endereco        string
	NomeCliente     string
}

func NovoPedido(nome, descricao string, dados DadosPedido, proximoID func() string) (Pedido, error) {
	if len(dados.Itens) == 0 {
		return Pedido{}, errors.New("o pedido precisa ter pelo menos um item")
	}
	if proximoID == nil {
		return Pedido{}, errors.New("o gerador de IDs é obrigatório")
	}

	id := proximoID()
	if id == "" {
		return Pedido{}, errors.New("o gerador retornou um ID vazio")
	}

	return Pedido{Nome: nome, Descricao: descricao, Itens: dados.Itens, id: id, NomeCliente: dados.NomeCliente}, nil
}

func (p *Pedido) Subtotal() float64 {
	total := 0.0
	for _, item := range p.Itens {
		total += item.Preco
	}
	return total
}

func (p *Pedido) ID() string {
	return p.id
}

func (p *Pedido) Total() float64 {
	return p.Subtotal() + p.TaxaAtendimento
}
