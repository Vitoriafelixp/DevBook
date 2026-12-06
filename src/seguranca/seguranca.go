 package seguranca

 import "golang.org/x/crypto/bcrypt"

 //Hash gera um hash a partir de uma senha
func Hash(senha string) ([]byte, error) {
 	return bcrypt.GenerateFromPassword([]byte(senha), bcrypt.MinCost)
 }

 //VerificarSenha compara uma senha com um hash
func VerificarSenha(senhaComHash string, senhaString string) error {
 	return bcrypt.CompareHashAndPassword([]byte(senhaComHash), []byte(senhaString))
 }

