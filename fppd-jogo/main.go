package main

import (
	"flag"
	"time"
)

func atualizarJogadoresEmBackground(jogo *Jogo) {
	for {
		jogo.OutrosJogadores = getOtherPlayers()
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	nomeJogador := flag.String("nome", "", "O nome que você usará no jogo (deixe em branco para o servidor atribuir um)")
	endServidor := flag.String("servidor", "localhost:8932", "Endereço do servidor no formato host:porta")
	arquivoMapa := flag.String("mapa", "mapa.txt", "Caminho para o arquivo do mapa")

	flag.Parse()

	connectToServer(*endServidor, *nomeJogador)

	// Inicializa a interface (termbox)
	interfaceIniciar()
	defer interfaceFinalizar()

	// Inicializa o jogo
	jogo := jogoNovo()
	if err := jogoCarregarMapa(*arquivoMapa, &jogo); err != nil {
		panic(err)
	}

	go atualizarJogadoresEmBackground(&jogo)

	// Desenha o estado inicial do jogo
	interfaceDesenharJogo(&jogo)

	// Loop principal de entrada
	for {
		evento := interfaceLerEventoTeclado()
		if continuar := personagemExecutarAcao(evento, &jogo); !continuar {
			break
		}
		interfaceDesenharJogo(&jogo)
	}
}
