package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
)

// Definimos a interface para salvar dados
type Saver interface {
	Save(data any) (string, error)
}

// Implementação que salva em JSON
type JSONSaver struct{}

func (j JSONSaver) Save(data any) (string, error) {
	result, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}
	return string(result), nil
}

// Implementação que salva em XML
type XMLSaver struct{}

func (x XMLSaver) Save(data any) (string, error) {
	result, err := xml.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}
	return string(result), nil
}

// Se amanhã eu quiser salvar em CSV, basta criar um novo Saver sem modificar código existente

// Função que usa a interface (não sabe como os dados serão salvos)
func SaveData(s Saver, data any) {
	output, err := s.Save(data)
	if err != nil {
		fmt.Println("Erro ao salvar:", err)
		return
	}
	fmt.Println(output)
}

func main() {
	user := map[string]string{
		"Nome": "Guilherme",
		"Role": "Dev Full Stack",
	}

	fmt.Println("=== JSON ===")
	SaveData(JSONSaver{}, user)

	fmt.Println("\n=== XML ===")
	SaveData(XMLSaver{}, user)
}
