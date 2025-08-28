package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// ------------------------
// 1️⃣ Entidade
// ------------------------
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ------------------------
// 2️⃣ Interfaces (abstrações)
// ------------------------

// UserRepository é a abstração da persistência
type UserRepository interface {
	Save(user User) error
}

// Logger é a abstração para logs
type Logger interface {
	Log(msg string)
}

// ✅ DIP: o serviço de alto nível dependerá dessas interfaces, não das implementações concretas.

// ------------------------
// 3️⃣ Implementações concretas
// ------------------------

// InMemoryUserRepository simula um banco em memória
type InMemoryUserRepository struct {
	users []User
}

func (r *InMemoryUserRepository) Save(user User) error {
	r.users = append(r.users, user)
	fmt.Println("User saved in memory:", user)
	return nil
}

// ConsoleLogger escreve logs no console
type ConsoleLogger struct{}

func (c ConsoleLogger) Log(msg string) {
	fmt.Println("LOG:", msg)
}

// ------------------------
// 4️⃣ Serviço de alto nível
// ------------------------
type UserService struct {
	repo   UserRepository // depende da abstração
	logger Logger         // depende da abstração
}

// Construtor: injeta dependências (implementações concretas são passadas via interface)
func NewUserService(repo UserRepository, logger Logger) *UserService {
	return &UserService{repo: repo, logger: logger}
}

// CreateUser encapsula a lógica de negócio de criação de usuário
func (s *UserService) CreateUser(user User) error {
	// Persistência via interface
	if err := s.repo.Save(user); err != nil {
		return err
	}
	// Logging via interface
	s.logger.Log(fmt.Sprintf("User created: %s", user.Name))
	return nil
}

// ✅ DIP: o UserService funciona sem se preocupar com detalhes de implementação
// do repositório ou do logger.

// ------------------------
// 5️⃣ Handler HTTP
// ------------------------
func UserHandler(service *UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		// Decodifica o JSON do corpo da requisição
		var user User
		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("Invalid body"))
			return
		}

		// Chama o serviço (depende só da abstração)
		if err := service.CreateUser(user); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("Could not create user"))
			return
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("User created successfully"))
	}
}

// ------------------------
// 6️⃣ Main
// ------------------------
func main() {
	// Implementações concretas
	repo := &InMemoryUserRepository{}
	logger := ConsoleLogger{}

	// Serviço de alto nível recebe as abstrações via injeção de dependência
	service := NewUserService(repo, logger)

	// Configuração do endpoint HTTP
	http.HandleFunc("/users", UserHandler(service))
	fmt.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

/*
Explicação do DIP na API

1- Interfaces como abstrações

UserRepository e Logger definem contratos, não implementações.

O serviço depende desses contratos, não de implementações concretas como InMemoryUserRepository ou ConsoleLogger.

2- Injeção de dependência

UserService recebe repo e logger pelo construtor.

Isso permite trocar implementações sem alterar o serviço.

3 - Baixo acoplamento

UserService não conhece detalhes do armazenamento nem do logger.

O handler HTTP só chama UserService, sem se preocupar com persistência ou logging.

4 - Testabilidade

Podemos criar FakeRepository e FakeLogger para testes unitários.

Nenhum teste depende de console, banco de dados ou arquivos reais.
*/
