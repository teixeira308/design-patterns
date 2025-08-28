package main

import "fmt"

// Interface Notificador
type Notificador interface {
	Enviar(mensagem string) error
}

// Implementação de Notificador via Email
type EmailNotificador struct {
	Email string
}

func (e EmailNotificador) Enviar(mensagem string) error {
	fmt.Printf("Enviando EMAIL para %s: %s\n", e.Email, mensagem)
	return nil
}

// Implementação de Notificador via SMS
type SMSNotificador struct {
	Numero string
}

func (s SMSNotificador) Enviar(mensagem string) error {
	fmt.Printf("Enviando SMS para %s: %s\n", s.Numero, mensagem)
	return nil
}

// Função que usa a interface (não sabe se é SMS ou Email)
func NotificarTodos(notificadores []Notificador, mensagem string) {
	for _, n := range notificadores {
		if err := n.Enviar(mensagem); err != nil {
			fmt.Println("Erro ao enviar:", err)
		}
	}
}

// Implementação "quebra contrato"
type FakeNotificador struct{}

func (f FakeNotificador) Enviar(mensagem string) error {
	// Aqui o contrato é violado: a mensagem não é enviada
	// Apenas imprime que não foi implementado
	fmt.Println("Não implementado: mensagem não enviada!")
	return nil
}

func main() {
	notificadores := []Notificador{
		EmailNotificador{Email: "guilherme@email.com"},
		SMSNotificador{Numero: "+55 11 99999-8888"},
		FakeNotificador{}, // quebra o LSP
	}

	NotificarTodos(notificadores, "Bem-vindo ao sistema!")
}

/*
🔎 Onde está o LSP aqui?

Tanto EmailNotificador quanto SMSNotificador honram o contrato da interface Notificador.

Qualquer um pode ser usado no lugar do outro, sem quebrar o código.

A função NotificarTodos não precisa saber qual implementação está sendo usada → isso é LSP funcionando.

O FakeNotificador não envia, apenas ignora → quebra o contrato.

Isso viola o LSP, porque quem usa a interface (NotificarTodos) espera que a mensagem seja enviada, mas não é.

Com LSP: todas as implementações cumprem o contrato → comportamento previsível.

Sem LSP: temos “tipos falsos” que dizem implementar a interface, mas não cumprem o que prometem → comportamento inesperado.

*/
