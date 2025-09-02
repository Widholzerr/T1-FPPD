// jogo.go - Funções para manipular os elementos do jogo, como carregar o mapa e mover o personagem
package main

import (
	"bufio"
	"math/rand"
	"os"
	"sync"
	"time"

	"github.com/nsf/termbox-go"
)

// Removed duplicate declaration of mutex

// Elemento representa qualquer objeto do mapa (parede, personagem, vegetação, etc)
type Elemento struct {
	simbolo  rune
	cor      Cor
	corFundo Cor
	tangivel bool // Indica se o elemento bloqueia passagem
}

// Jogo contém o estado atual do jogo
type Jogo struct {
	Mapa           [][]Elemento // grade 2D representando o mapa
	PosX, PosY     int          // posição atual do personagem
	UltimoVisitado Elemento     // elemento que estava na posição do personagem antes de mover
	StatusMsg      string       // mensagem para a barra de status
}

// Elementos visuais do jogo
var (
	Personagem = Elemento{'☺', CorCinzaEscuro, CorPadrao, true}
	Inimigo    = Elemento{'☠', CorVermelho, CorPadrao, true}
	Parede     = Elemento{'▤', CorParede, CorFundoParede, true}
	Vegetacao  = Elemento{'♣', CorVerde, CorPadrao, false}
	Vazio      = Elemento{' ', CorPadrao, CorPadrao, false}
	CorCiano   = Cor(6) // Define CorCiano as a valid color constant
	CorMagenta = Cor(5) // Define CorMagenta as a valid color constant
)

// Cria e retorna uma nova instância do jogo
func jogoNovo() Jogo {
	// O ultimo elemento visitado é inicializado como vazio
	// pois o jogo começa com o personagem em uma posição vazia
	return Jogo{UltimoVisitado: Vazio}
}

// Lê um arquivo texto linha por linha e constrói o mapa do jogo
func jogoCarregarMapa(nome string, jogo *Jogo) error {
	arq, err := os.Open(nome)
	if err != nil {
		return err
	}
	defer arq.Close()

	scanner := bufio.NewScanner(arq)
	y := 0
	for scanner.Scan() {
		linha := scanner.Text()
		var linhaElems []Elemento
		for x, ch := range linha {
			e := Vazio
			switch ch {
			case Parede.simbolo:
				e = Parede
			case Inimigo.simbolo:
				e = Inimigo
			case Vegetacao.simbolo:
				e = Vegetacao
			case Personagem.simbolo:
				jogo.PosX, jogo.PosY = x, y // registra a posição inicial do personagem
			}
			linhaElems = append(linhaElems, e)
		}
		jogo.Mapa = append(jogo.Mapa, linhaElems)
		y++
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}

// Calcula o valor absoluto de um número inteiro
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func iniciarArmadilha(jogo *Jogo, x, y int, canalAlerta chan<- string) {
	go func() {
		armadilhaAtivada := false

		for {
			time.Sleep(50 * time.Millisecond)

			mutex.Lock()
			px, py := jogo.PosX, jogo.PosY

			// Distância de Manhattan
			dist := abs(px-x) + abs(py-y)

			// Se estiver perto da armadilha, ativa o alerta e muda o estado do mapa
			if dist == 1 && !armadilhaAtivada {
				CorPreto := Cor(0)
				jogo.Mapa[y][x] = Elemento{'▲', CorVermelho, CorPreto, true}
				canalAlerta <- "Armadilha ativada!"
				interfaceDesenharJogo(jogo)
				armadilhaAtivada = true
			}

			// Se o jogador cair na armadilha (distância 0)
			if dist == 0 {
				interfaceLimparTela()
				msg := "Você caiu na armadilha!"

				// Exibe a mensagem na tela
				for i, c := range msg {
					termbox.SetCell(i, 0, c, CorVermelho, CorPadrao)
				}
				interfaceAtualizarTela()

				// Fecha o jogo após 2 segundos
				mutex.Unlock()
				time.Sleep(2 * time.Second)
				interfaceFinalizar()
				os.Exit(0) // Encerra o programa

			}

			mutex.Unlock()
		}
	}()
}

var mutex sync.Mutex

func iniciarInimigo(jogo *Jogo, x, y int) {
	jogo.Mapa[y][x] = Inimigo

	go func() {
		for {
			time.Sleep(2 * time.Second)

			dx := []int{0, 1, 0, -1}
			dy := []int{-1, 0, 1, 0}
			dir := rand.Intn(4)

			nx, ny := x+dx[dir], y+dy[dir]

			mutex.Lock()
			if jogoPodeMoverPara(jogo, nx, ny) {
				jogoMoverElemento(jogo, x, y, dx[dir], dy[dir])
				x, y = nx, ny
			}
			interfaceDesenharJogo(jogo)
			mutex.Unlock()
		}
	}()
}

func iniciarNPCComComunicacao(jogo *Jogo, canalProximidade, canalComando <-chan string) {
	x, y := 15, 10
	jogo.Mapa[y][x] = Elemento{'☻', CorMagenta, CorPadrao, true}

	go func() {
		for {
			time.Sleep(1 * time.Second)

			mutex.Lock()
			// Verifica proximidade com jogador
			dist := abs(jogo.PosX-x) + abs(jogo.PosY-y)
			if dist <= 1 {
				jogo.StatusMsg = "Olá, viajante!"
				interfaceDesenharJogo(jogo)
				mutex.Unlock()
				continue
			}

			// Movimento aleatório
			dir := rand.Intn(4)
			dx := []int{0, 1, 0, -1}
			dy := []int{-1, 0, 1, 0}
			nx, ny := x+dx[dir], y+dy[dir]

			if jogoPodeMoverPara(jogo, nx, ny) {
				jogoMoverElemento(jogo, x, y, dx[dir], dy[dir])
				x, y = nx, ny
			}
			mutex.Unlock()
		}
	}()
}

// Verifica se o personagem pode se mover para a posição (x, y)
func jogoPodeMoverPara(jogo *Jogo, x, y int) bool {
	// Verifica se a coordenada Y está dentro dos limites verticais do mapa
	if y < 0 || y >= len(jogo.Mapa) {
		return false
	}

	// Verifica se a coordenada X está dentro dos limites horizontais do mapa
	if x < 0 || x >= len(jogo.Mapa[y]) {
		return false
	}

	// Verifica se o elemento de destino é tangível (bloqueia passagem)
	if jogo.Mapa[y][x].tangivel {
		return false
	}

	// Pode mover para a posição
	return true
}

// Move um elemento para a nova posição
func jogoMoverElemento(jogo *Jogo, x, y, dx, dy int) {
	nx, ny := x+dx, y+dy

	// Obtem elemento atual na posição
	elemento := jogo.Mapa[y][x] // guarda o conteúdo atual da posição

	jogo.Mapa[y][x] = jogo.UltimoVisitado   // restaura o conteúdo anterior
	jogo.UltimoVisitado = jogo.Mapa[ny][nx] // guarda o conteúdo atual da nova posição
	jogo.Mapa[ny][nx] = elemento            // move o elemento
}
