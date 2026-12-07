package precios

import (
    "errors"
    "fmt"
    "strings"
)

const TasaIVA = 0.15

// Array fijo de 4 elementos (Unidad 1) con los métodos de pago permitidos.
var MetodosPago = [4]string{"Transferencia", "Tarjeta", "Efectivo", "Deuna"}

var (
    ErrMetodoPagoInvalido = errors.New("método de pago no permitido")
    ErrDescuentoInvalido  = errors.New("el descuento debe estar entre 0% y 50%")
)

type DetallePrecio struct {
    subtotal   float64
    descuento  float64
    iva        float64
    total      float64
    metodoPago string
}

func (d DetallePrecio) Subtotal() float64  { return d.subtotal }
func (d DetallePrecio) Descuento() float64 { return d.descuento }
func (d DetallePrecio) IVA() float64       { return d.iva }
func (d DetallePrecio) Total() float64     { return d.total }
func (d DetallePrecio) MetodoPago() string { return d.metodoPago }

func ValidarMetodoPago(metodo string) (string, error) {
    limpio := strings.TrimSpace(metodo)
    for _, permitido := range MetodosPago {
        if strings.EqualFold(permitido, limpio) {
            return permitido, nil
        }
    }
    return "", fmt.Errorf("%w: '%s' (permitidos: %v)", ErrMetodoPagoInvalido, metodo, MetodosPago)
}

func CalcularDesglose(subtotal, porcentajeDesc float64, metodo string) (DetallePrecio, error) {
    if subtotal <= 0 {
        return DetallePrecio{}, errors.New("el subtotal debe ser mayor a $0")
    }
    if porcentajeDesc < 0 || porcentajeDesc > 50 {
        return DetallePrecio{}, ErrDescuentoInvalido
    }
    metodoValido, err := ValidarMetodoPago(metodo)
    if err != nil {
        return DetallePrecio{}, err
    }

    montoDesc := subtotal * (porcentajeDesc / 100.0)
    baseImponible := subtotal - montoDesc
    montoIVA := baseImponible * TasaIVA
    total := baseImponible + montoIVA

    return DetallePrecio{
        subtotal:   subtotal,
        descuento:  montoDesc,
        iva:        montoIVA,
        total:      total,
        metodoPago: metodoValido,
    }, nil
}
