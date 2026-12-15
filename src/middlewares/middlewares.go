package middlewares

import (
	"fmt"
	"net/http"
	"api/src/autenticacao"
)

func Logger (proximaFuncao http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("\n %s %s %s",r.Method, r.RequestURI, r.Host)
		proximaFuncao.ServeHTTP(w, r)
	}
}

func Autenticar (proximaFuncao http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if erro := autenticacao.ValidarToken(r); erro != nil {
			http.Error(w, "Erro ao autenticar usuário", http.StatusUnauthorized)
			return
		}
		proximaFuncao(w, r)
	}
	}