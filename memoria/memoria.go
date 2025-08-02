package main

import (
	"os"

	fmemoria "github.com/sisoputnfrba/tp-golang/memoria/funciones"
	"github.com/sisoputnfrba/tp-golang/memoria/global"
	"github.com/sisoputnfrba/tp-golang/utils/comunicacion"
)
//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
func main() {
	comunicacion.VerificarParametros(1)
	configPath := os.Args[1]
	fmemoria.IniciarConfiguracionMemoria(configPath)
	global.MemoriaLogger = fmemoria.ConfigurarLog()
	fmemoria.IniciarMemoriaUsuario()
	fmemoria.LimpiarSwap()
	fmemoria.LevantarServidorMemoria()
	global.MemoriaLogger.Close()
}
