package main

import "fmt"

type pedido struct {
	nome            string
	descricao       string
	preco           float64
	categoria       string
	tempoPreparoMin int
}

type restaurante struct {
	pedidos []pedido
}

func (r *restaurante) adicionarPedido(p pedido) {
	r.pedidos = append(r.pedidos, p)
	fmt.Println("Pedido adicionado com sucesso!")
}

func (r *restaurante) listarPedidos() {
	if len(r.pedidos) == 0 {
		fmt.Println("Nenhum pedido registrado.")
		return
	}
	for i, p := range r.pedidos {
		fmt.Printf("Pedido %d: %s - %s - R$%.2f - %s - %d minutos\n", i+1, p.nome, p.descricao, p.preco, p.categoria, p.tempoPreparoMin)
	}
}

func (r *restaurante) listarTotal() *pedido {

	total := 0.0

	if len(r.pedidos) == 0 {
		fmt.Println("Nenhum pedido registrado.")
		return nil
	}
	for p := range r.pedidos {
		total += r.pedidos[p].preco
		fmt.Printf("Total do pedido %d: R$%.2f\n", p+1, total)
	}
	return nil
}

func main() {

	pedido1 := pedido{
		nome:            "Pizza",
		descricao:       "Pizza clássica com molho de tomate, mussarela e manjericão.",
		preco:           15.90,
		categoria:       "Salgados",
		tempoPreparoMin: 20,
	}

	pedido2 := pedido{
		nome:            "Cafe",
		descricao:       "Café expresso feito com grãos selecionados.",
		preco:           6.50,
		categoria:       "Bebidas",
		tempoPreparoMin: 5,
	}

	fmt.Println("Bem-vindo ao nosso restaurante!")

	restaurante1 := restaurante{}
	restaurante1.adicionarPedido(pedido1)
	restaurante1.adicionarPedido(pedido2)
	restaurante1.listarPedidos()
	restaurante1.listarTotal()
}
