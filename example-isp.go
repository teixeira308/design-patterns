package main

//PRIMEIRO ✅ Violando o ISP (interface “gorda”)

//Problema: o PedidoRepository é obrigado a implementar Cache e Notificar, mesmo sem precisar.
//Isso viola o ISP.

import "fmt"

// Interface muito grande, "gorda"
type Pedido interface {
	Salvar()
	Cache()
	Notificar()
}

// Um repositório só deveria salvar, mas é forçado a implementar tudo
type PedidoRepository struct{}

func (p PedidoRepository) Salvar() {
	fmt.Println("Pedido salvo no banco de dados")
}

func (p PedidoRepository) Cache() {
	// Não faz sentido aqui
	fmt.Println("Pedido em cache (implementação forçada)")
}

func (p PedidoRepository) Notificar() {
	// Não faz sentido aqui
	fmt.Println("Notificação enviada (implementação forçada)")
}

func main() {
	var pedido Pedido = PedidoRepository{}
	pedido.Salvar()
	pedido.Cache()
	pedido.Notificar()
}


//----------

package main
//APLICANDO ISP CORRETAMENTE
import "fmt"

// Interfaces pequenas e específicas
type PedidoWriter interface {
	Salvar()
}

type PedidoCacher interface {
	Cache()
}

type Notificador interface {
	Notificar()
}

// Repositório só precisa salvar
type PedidoRepository struct{}

func (p PedidoRepository) Salvar() {
	fmt.Println("Pedido salvo no banco de dados")
}

// Serviço de cache só precisa cachear
type PedidoCache struct{}

func (c PedidoCache) Cache() {
	fmt.Println("Pedido armazenado em cache")
}

// Serviço de notificação só precisa notificar
type EmailNotificador struct{}

func (n EmailNotificador) Notificar() {
	fmt.Println("Email de confirmação enviado")
}

// Funções consomem apenas o que precisam
func ProcessarPedido(w PedidoWriter, c PedidoCacher, n Notificador) {
	w.Salvar()
	c.Cache()
	n.Notificar()
}

// Função que só precisa salvar e notificar (sem cache)
func ProcessarPedidoSimples(w PedidoWriter, n Notificador) {
	w.Salvar()
	n.Notificar()
}

func main() {
	repo := PedidoRepository{}
	cache := PedidoCache{}
	notificador := EmailNotificador{}

	ProcessarPedido(repo, cache, notificador)
	ProcessarPedidoSimples(repo, notificador) //sem cache, sem obrigar a fazer o objeto

}


/*
Onde está o ISP aqui?

Interfaces segregadas: PedidoWriter, PedidoCacher, Notificador.

Cada struct implementa só o que faz sentido:

PedidoRepository só salva.

PedidoCache só faz cache.

EmailNotificador só envia notificações.

A função ProcessarPedido recebe as dependências necessárias sem forçar ninguém a implementar métodos inúteis.
Vantagem: mais flexível, mais fácil de manter, e cada componente pode ser testado isoladamente.

O que acontece aqui?

ProcessarPedidoSimples não depende de PedidoCacher, porque não precisa.

Nenhuma struct é forçada a implementar métodos extras.

Se houver outro fluxo (ProcessarPedidoCompleto) que usa cache, aí sim você cria outra função com a dependência extra.

Esse é justamente o benefício do ISP:
Cada função/serviço/struct só sabe o que realmente precisa saber.
Nada de “interfaces gordas” que obrigam dependências desnecessárias.


*/