package main

import "fmt"

// ------------------------
// Interface (abstração)
// ------------------------
type Logger interface {
	Log(mensagem string)
}

// ------------------------
// Implementações concretas
// ------------------------

// Logger que escreve no console
type ConsoleLogger struct{}

func (c ConsoleLogger) Log(mensagem string) {
	fmt.Println("Console:", mensagem)
}

// Logger que escreve em arquivo (simulado)
type FileLogger struct{}

func (f FileLogger) Log(mensagem string) {
	fmt.Println("Arquivo:", mensagem)
}

// ------------------------
// Módulo de alto nível (depende de abstração)
// ------------------------
type UsuarioService struct {
	logger Logger // depende da interface, não do concreto
}

func NovoUsuarioService(logger Logger) *UsuarioService {
	return &UsuarioService{logger: logger}
}

func (s *UsuarioService) CriarUsuario(nome string) {
	// lógica de negócio
	s.logger.Log("Usuário criado: " + nome)
}

// ------------------------
// Uso
// ------------------------
func main() {
	console := ConsoleLogger{}
	file := FileLogger{}

	service1 := NovoUsuarioService(console)
	service2 := NovoUsuarioService(file)

	service1.CriarUsuario("Guilherme")
	service2.CriarUsuario("Maria")

	/*
			Criamos dois serviços diferentes, cada um com um logger distinto.

		Chamando CriarUsuario, o serviço não precisa saber se é console ou arquivo.

		Isso é Dependency Inversion Principle na prática: alto nível depende de abstração, baixo nível implementa a abstração.
	*/
}

/*
O que o DIP garante aqui

UsuarioService não depende de implementações concretas (ConsoleLogger ou FileLogger).

Ele depende da interface Logger.

Podemos trocar a implementação do logger a qualquer momento sem mudar o serviço.

Facilita testes, pois podemos passar um logger fake/mock.

Benefícios desse padrão

Flexibilidade: mudar o logger não exige mexer no UsuarioService.

Testabilidade: dá pra passar um FakeLogger em testes.

Desacoplamento: alto nível e baixo nível não ficam presos um ao outro.

Escalabilidade: novas implementações de Logger podem ser adicionadas sem tocar no serviço.

*/
