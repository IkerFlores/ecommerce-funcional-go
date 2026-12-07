package funcional

// Filtrar recorre un slice sin modificarlo y devuelve un nuevo slice
// únicamente con los elementos que cumplen la condición (predicado).
func Filtrar[T any](elementos []T, criterio func(T) bool) []T {
    resultado := make([]T, 0)
    for _, elem := range elementos {
        if criterio(elem) {
            resultado = append(resultado, elem)
        }
    }
    return resultado
}

// Mapear transforma cada elemento de tipo T en un nuevo elemento de tipo R
// sin alterar la colección original.
func Mapear[T any, R any](elementos []T, transformador func(T) R) []R {
    resultado := make([]R, 0, len(elementos))
    for _, elem := range elementos {
        resultado = append(resultado, transformador(elem))
    }
    return resultado
}

// Reducir acumula todos los elementos de un slice en un único resultado final.
func Reducir[T any, R any](elementos []T, inicial R, acumulador func(R, T) R) R {
    acumulado := inicial
    for _, elem := range elementos {
        acumulado = acumulador(acumulado, elem)
    }
    return acumulado
}
