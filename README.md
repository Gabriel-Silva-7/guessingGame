# Jogo da Adivinhação

Um jogo simples de adivinhação de números desenvolvido em Go.

## Como Jogar

1. O programa gera um número aleatório entre 0 e 100
2. Você tem 10 tentativas para adivinhar o número correto
3. Após cada tentativa, recebe uma dica se o número é maior ou menor
4. Ganhe acertando o número dentro das 10 tentativas!

## Como Executar

Certifique-se de ter o Go instalado em seu sistema e execute:

```bash
go run main.go
```

## Funcionalidades

- Geração de número aleatório entre 0-100
- Validação de entrada (aceita apenas números inteiros)
- Limite de 10 tentativas
- Dicas após cada tentativa (maior/menor)
- Histórico de tentativas exibido ao final

## Exemplo de Jogo

```
Jogo da Adivinhação
Um número aleatório será sorteado. Tente acertar. O número é um inteiro entre 0 e 100
Qual é o seu chute?
50
Você errou. O número sorteado é maior que 50
Qual é o seu chute?
75
Você errou. O número sorteado é menor que 75
Qual é o seu chute?
62
Parabéns! O número era: 62
Você acertou em 3 tentativas
Essas foram as suas tentativas: [50 75]
```

## Tecnologias

- Go 1.24.5
- Biblioteca padrão do Go
# guessingGame
