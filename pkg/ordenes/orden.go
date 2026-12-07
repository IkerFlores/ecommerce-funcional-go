package ordenes

import (
    "errors"
    "fmt"
    "time"

    "github.com/google/uuid"

    "github.com/ikerflores/ecommerce-funcional-go/pkg/carrito"
    "github.com/ikerflores/ecommerce-funcional-go/pkg/precios"
)

// Array fijo de 3 elementos (Unidad 1) con los estados posibles de una orden.
var EstadosOrden = [3]string{"Pendiente", "Pagada", "Enviada"}

var (
    ErrOrdenVacia         = errors.New("no se puede generar una orden sin productos")
    ErrTransicionInvalida = errors.New("la orden ya está en estado 'Enviada' y no puede avanzar más")
)

// Mostrable define la interfaz polimórfica (Unidad 3) para imprimir filas en consola.
type Mostrable interface {
    FilaTabla() []string
}

// Calculable define la interfaz polimórfica (Unidad 3) para cálculos monetarios.
type Calculable interface {
    CalcularTotal() float64
}

type Orden struct {
    id        string
    fecha     time.Time
    items     []carrito.ItemCarrito
    detalle   precios.DetallePrecio
    estadoIdx int
}

func NuevaOrden(items []carrito.ItemCarrito, detalle precios.DetallePrecio) (Orden, error) {
    if len(items) == 0 {
        return Orden{}, ErrOrdenVacia
    }
    return Orden{
        id:        uuid.NewString()[:8],
        fecha:     time.Now(),
        items:     items,
        detalle:   detalle,
        estadoIdx: 0,
    }, nil
}

func (o Orden) ID() string             { return o.id }
func (o Orden) Estado() string         { return EstadosOrden[o.estadoIdx] }
func (o Orden) CalcularTotal() float64 { return o.detalle.Total() }

func (o *Orden) AvanzarEstado() error {
    if o.estadoIdx >= len(EstadosOrden)-1 {
        return ErrTransicionInvalida
    }
    o.estadoIdx++
    return nil
}

func (o Orden) FilaTabla() []string {
    return []string{
        o.id,
        o.fecha.Format("2006-01-02 15:04"),
        fmt.Sprintf("$%.2f", o.detalle.Subtotal()),
        fmt.Sprintf("-$%.2f", o.detalle.Descuento()),
        fmt.Sprintf("$%.2f", o.detalle.IVA()),
        fmt.Sprintf("$%.2f", o.detalle.Total()),
        o.detalle.MetodoPago(),
        o.Estado(),
    }
}
