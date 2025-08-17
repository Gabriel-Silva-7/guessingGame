package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

func main() {
	randomNumber := rand.Int64N(101)
	
	fmt.Println("Jogo da Adivinhação")
	fmt.Println("Um número aleatório será sorteado. Tente acertar. O número é um inteiro entre 0 e 100")

	scanner := bufio.NewScanner(os.Stdin)
	guesses := [10]int64{}

	for i := 0; i < 10; {
		fmt.Println("Qual é o seu chute?")
		scanner.Scan()
		guess := scanner.Text()
		guess = strings.TrimSpace(guess)

		guessInt, err := strconv.ParseInt(guess, 10, 64)
		if err != nil {
			fmt.Println("O seu chute tem que ser um número inteiro")
			continue
		}

		switch{
		case guessInt < randomNumber:
			fmt.Println("Você errou. O número sorteado é maior que", guessInt)
		case guessInt > randomNumber:
			fmt.Println("Você errou. O número sorteado é menor que", guessInt)
		case guessInt == randomNumber:
			fmt.Printf(
				"Parabéns! O número era: %d\n" +
				"Você acertou em %d tentativas\n" +
				"Essas foram as suas tentativas: %v", randomNumber, i+1, guesses[:i])
			return
		}

		guesses[i] = guessInt
		i++
	}

	fmt.Printf(
	"Infelizmente, você não acertou o número, que era: %d\n" +
	"Você teve 10 tentativas.\n" +
	"Essas foram as suas tentativas: %v", randomNumber, guesses)
}
