package pagamento

type Solicitacao struct {
	PedidoID      string
	ValorCentavos int64
}

type Processador interface {
	Processar(Solicitacao) (string, error)
}

type GeradorComprovante interface {
	Gerar(Solicitacao, string) string
}

type ValidadorAntifraude interface {
	Validar(Solicitacao) error
}

type Fabrica interface {
	CriarProcessador() Processador
	CriarGeradorComprovante() GeradorComprovante
	CriarValidadorAntifraude() ValidadorAntifraude
}

func Pagar(fabrica Fabrica, solicitacao Solicitacao) (string, error) {
	if err := fabrica.CriarValidadorAntifraude().Validar(solicitacao); err != nil {
		return "", err
	}
	autorizacao, err := fabrica.CriarProcessador().Processar(solicitacao)
	if err != nil {
		return "", err
	}
	return fabrica.CriarGeradorComprovante().Gerar(solicitacao, autorizacao), nil
}
