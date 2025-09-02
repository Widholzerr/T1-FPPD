// main.go - Loop principal do jogo
package main

import (
	"os"
)

func main() {
	// Inicializa a interface (termbox)
	interfaceIniciar()
	defer interfaceFinalizar()

	// Usa "mapa.txt" como arquivo padrão ou lê o primeiro argumento
	mapaFile := "mapa.txt"
	if len(os.Args) > 1 {
		mapaFile = os.Args[1]
	}

	// Inicializa o jogo
	jogo := jogoNovo()
	if err := jogoCarregarMapa(mapaFile, &jogo); err != nil {
		panic(err)
	}

	// Desenha o estado inicial do jogo
	interfaceDesenharJogo(&jogo)

	canalArmadilha := make(chan string)
	canalProximidade := make(chan string)
	canalComandoNPC := make(chan string)

	// Inicia elementos concorrentes
	iniciarInimigo(&jogo, 10, 4)
	iniciarArmadilha(&jogo, 25, 5, canalArmadilha)
	iniciarNPCComComunicacao(&jogo, canalProximidade, canalComandoNPC)

	// Loop principal de entrada
	for {
		evento := interfaceLerEventoTeclado()
		if continuar := personagemExecutarAcao(evento, &jogo); !continuar {
			break
		}
		interfaceDesenharJogo(&jogo)
	}
}
