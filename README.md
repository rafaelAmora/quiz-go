# 🎮 Quiz Game em Go

Um jogo de quiz interativo via terminal que lê perguntas de um arquivo CSV. Projeto desenvolvido para aprender Go.

## Pré-requisitos

- Go 1.18+

## Como usar

```bash
git clone https://github.com/rafaelAmora/quiz-go.git
cd quiz-go
go run main.go
```

## Formato do CSV

O arquivo `quiz-go.csv` deve seguir o padrão abaixo, com a primeira linha sendo o cabeçalho:

```
pergunta,opcao1,opcao2,opcao3,opcao4,resposta_correta
Qual é a capital do Brasil?,Rio de Janeiro,Brasília,Salvador,Curitiba,2
```

Cada linha deve ter exatamente 6 colunas: a pergunta, as 4 opções e o número da resposta correta (1 a 4).

## Funcionalidades

- Leitura de perguntas via CSV
- Validação de entrada do usuário
- Sistema de pontuação (+10 por acerto)
- Destaque visual com cores ANSI

## Estrutura

```
quiz-go/
├── main.go       # Lógica do jogo
├── quiz-go.csv   # Perguntas e respostas
└── README.md
```

## Dependências

Apenas bibliotecas padrão do Go (`bufio`, `encoding/csv`, `fmt`, `os`, `strconv`, `strings`).
