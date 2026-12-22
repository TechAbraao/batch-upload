package internal

import (
	"errors"
	"fmt"
	"github.com/go-playground/validator/v10"
)

func ParseBindError(err error) []string {
	// Func: ParseBindError
	// Description: Essa função recebe um erro de binding do Gin e verifica se é do tipo ValidationErrors. Se for, ela itera sobre os erros de validação e cria uma lista de mensagens de erro formatadas. Caso contrário, retorna uma lista contendo apenas a mensagem de erro original.
	// Parâmetros:
	// - err: O erro de binding recebido do Gin.
	// Retorno:
	// - Uma lista de strings contendo mensagens de erro formatadas.

	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		msgs := make([]string, 0, len(ve))
		for _, fe := range ve {
			msgs = append(msgs, fmt.Sprintf(
				"Validação do campo '%s' falhou na tag '%s'", fe.Field(), fe.Tag(),
			))
		}
		return msgs
	}
	return []string{err.Error()}
}
