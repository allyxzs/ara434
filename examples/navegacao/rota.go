// Pacote de exemplo do ARA 434 Bússola: uma rota fictícia cujos
// marcadores têm autor e data escritos, para a demo ser determinística.
package navegacao

// FIXME(rafael, 2022-06-01): a rota ignora a maré e encalha no baixio
func Rota(origem, destino string) []string {
	// NOTE(joao, 2026-10-01): coordenadas em graus decimais, sempre
	return []string{origem, destino}
}

// XXX(rafael, 2023-12-25): distância euclidiana serve até cruzar o meridiano
func Distancia(a, b float64) float64 {
	return a - b
}
