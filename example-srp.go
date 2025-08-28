package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// --- 1ª responsabilidade: representar o dado ---
type User struct {
	Name string
	Role string
}

// --- 2ª responsabilidade: serializar um User ---
type UserSerializer struct{}

func (s UserSerializer) ToJSON(user User) (string, error) {
	result, err := json.MarshalIndent(user, "", "  ")
	if err != nil {
		return "", err
	}
	return string(result), nil
}

// --- 3ª responsabilidade: salvar em arquivo ---
type FileStorage struct{}

func (fs FileStorage) SaveToFile(filename string, content string) error {
	return os.WriteFile(filename, []byte(content), 0644)
}

// --- Uso prático ---
func main() {
	user := User{Name: "Guilherme", Role: "Dev Full Stack"}

	// Serializar
	serializer := UserSerializer{}
	jsonData, err := serializer.ToJSON(user)
	if err != nil {
		fmt.Println("Erro ao serializar:", err)
		return
	}

	// Salvar
	storage := FileStorage{}
	if err := storage.SaveToFile("user.json", jsonData); err != nil {
		fmt.Println("Erro ao salvar arquivo:", err)
		return
	}

	fmt.Println("Usuário salvo em user.json")
}

/*
Onde está o SRP aqui?

User → só representa os dados do usuário.

UserSerializer → só cuida da serialização (transformar em JSON).

FileStorage → só cuida de persistência em arquivo.

➡ Se amanhã eu quiser salvar em banco de dados, eu crio outro DatabaseStorage.
➡ Se quiser serializar em XML, crio um UserXMLSerializer.

Cada struct tem uma única responsabilidade, e não uma “bola de neve” de funções misturadas.
*/
