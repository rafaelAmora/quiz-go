package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Question struct {
	Text    string
	Options []string
	Answer  int
}

type GameState struct {
	Name      string
	Points    int
	Questions []Question
}

func (g *GameState) Init() {
	fmt.Println("🎮 Seja bem-vindo(a) ao Quiz!")
	fmt.Print("Digite seu nome: ")

	reader := bufio.NewReader(os.Stdin)
	name, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println("❌ Não foi possível ler seu nome. Encerrando o jogo.")
		return
	}

	g.Name = strings.TrimSpace(name)
	fmt.Printf("\n🚀 Vamos ao jogo, %s!\n\n", g.Name)
}

func (g *GameState) ProcessCSV() {
	file, err := os.Open("./quiz-go.csv")
	if err != nil {
		fmt.Println("❌ Erro ao abrir o arquivo 'quiz-go.csv'. Verifique se ele existe.")
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		fmt.Println("❌ Erro ao ler o conteúdo do CSV.")
		return
	}

	for i, record := range records {
		if i == 0 {
			continue // pula cabeçalho
		}

		if len(record) < 6 {
			fmt.Println("⚠️ Linha inválida no CSV, pulando...")
			continue
		}

		answer, err := toInt(record[5])
		if err != nil {
			fmt.Println("⚠️ Erro ao converter resposta correta, pulando pergunta...")
			continue
		}

		question := Question{
			Text:    record[0],
			Options: record[1:5],
			Answer:  answer,
		}

		g.Questions = append(g.Questions, question)
	}
}

func (g *GameState) Run() {
	if len(g.Questions) == 0 {
		fmt.Println("❌ Nenhuma pergunta disponível. Verifique o CSV.")
		return
	}

	reader := bufio.NewReader(os.Stdin)

	for i, question := range g.Questions {
		fmt.Printf("\033[33m%d. %s\033[0m\n", i+1, question.Text)

		for j, option := range question.Options {
			fmt.Printf("[%d] %s\n", j+1, option)
		}

		fmt.Print("👉 Digite sua resposta: ")

		var answer int

		for {
			input, _ := reader.ReadString('\n')
			clean := strings.TrimSpace(input)

			val, err := toInt(clean)
			if err != nil {
				fmt.Println("⚠️ Entrada inválida! Digite apenas números (ex: 1, 2, 3...)")
				continue
			}

			answer = val
			break
		}

		if answer == question.Answer {
			fmt.Printf("✅ Boa! Você acertou!\n")
			g.Points += 10
		} else {
			fmt.Printf("❌ Errou! A resposta correta era: %d\n\n", question.Answer)
		}
	}
}

func main() {
	game := &GameState{}

	game.ProcessCSV()
	game.Init()
	game.Run()

	fmt.Println("\n==============================")
	fmt.Printf("🏁 Fim de jogo, %s!\n", game.Name)
	fmt.Printf("🎯 Sua pontuação: %d pontos\n", game.Points)
	fmt.Println("==============================")
}

func toInt(s string) (int, error) {
	i, err := strconv.Atoi(s)
	if err != nil {
		return 0, errors.New("entrada inválida")
	}
	return i, nil
}
