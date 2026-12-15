package rotas

import (
	"net/http"

	"api/src/controllers"
)

var rotasLogin = Rota{
	URI:                "/login",
	Metodo:             http.MethodPost,
	Funcao:             controllers.Login,
	RequerAutenticacao: false,
}
