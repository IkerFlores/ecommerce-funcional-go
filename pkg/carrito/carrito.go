package carrito

import (
    "errors"
    "fmt"
    "strings"

    "github.com/ikerflores/ecommerce-funcional-go/pkg/catalogo"
    "github.com/ikerflores/ecommerce-funcional-go/pkg/funcional"
)

type ItemCarrito struct {
    producto catalogo.Producto
    cantidad int
}

func NuevoItemCarrito(prod catalogo.Producto, cantidad int) (ItemCarrito, error) {
    if cantidad <= 0 {
        return ItemCarrito{}, errors.New("la cantidad a agregar debe ser mayor a 0")
    }
    if cantidad > prod.Stock() {
        return ItemCarrito{}, fmt.Errorf("%w (disponible: %d)", catalogo.ErrStockInsuficiente, prod.Stock())
    }
    return ItemCarrito{producto: prod, cantidad: cantidad}, nil
}

func (i ItemCarrito) Producto() catalogo.Producto { return i.producto }
func (i ItemCarrito) Cantidad() int               { return i.cantidad }

func (i ItemCarrito) CalcularTotal() float64 {
    return i.producto.Precio() * float64(i.cantidad)
}

func (i ItemCarrito) FilaTabla() []string {
    return []string{
        i.producto.SKU(),
        i.producto.Nombre(),
        fmt.Sprintf("%d", i.cantidad),
        fmt.Sprintf("$%.2f", i.producto.Precio()),
        fmt.Sprintf("$%.2f", i.CalcularTotal()),
    }
}

type Carrito struct {
    items      []ItemCarrito
    cantidades map[string]int
}

func NuevoCarrito() Carrito {
    return Carrito{
        items:      make([]ItemCarrito, 0),
        cantidades: make(map[string]int),
    }
}

// Agregar retorna un NUEVO Carrito sin mutar el anterior (inmutabilidad funcional).
func (c Carrito) Agregar(prod catalogo.Producto, cantidad int) (Carrito, error) {
    if cantidad <= 0 {
        return c, errors.New("la cantidad debe ser al menos 1")
    }
    sku := strings.ToUpper(prod.SKU())
    cantidadAcumulada := c.cantidades[sku] + cantidad
    if cantidadAcumulada > prod.Stock() {
        return c, fmt.Errorf("%w: intentas tener %d y solo hay %d en stock", catalogo.ErrStockInsuficiente, cantidadAcumulada, prod.Stock())
    }

    nuevasCantidades := make(map[string]int, len(c.cantidades)+1)
    for k, v := range c.cantidades {
        nuevasCantidades[k] = v
    }
    nuevasCantidades[sku] = cantidadAcumulada

    nuevosItems := make([]ItemCarrito, 0, len(c.items)+1)
    actualizado := false
    for _, item := range c.items {
        if item.Producto().SKU() == sku {
            nuevoItem, err := NuevoItemCarrito(prod, cantidadAcumulada)
            if err != nil {
                return c, err
            }
            nuevosItems = append(nuevosItems, nuevoItem)
            actualizado = true
        } else {
            nuevosItems = append(nuevosItems, item)
        }
    }

    if !actualizado {
        nuevoItem, err := NuevoItemCarrito(prod, cantidadAcumulada)
        if err != nil {
            return c, err
        }
        nuevosItems = append(nuevosItems, nuevoItem)
    }

    return Carrito{items: nuevosItems, cantidades: nuevasCantidades}, nil
}

func (c Carrito) Items() []ItemCarrito {
    copia := make([]ItemCarrito, len(c.items))
    copy(copia, c.items)
    return copia
}

func (c Carrito) EstaVacio() bool {
    return len(c.items) == 0
}

func (c Carrito) CalcularTotal() float64 {
    return funcional.Reducir(c.items, 0.0, func(acum float64, item ItemCarrito) float64 {
        return acum + item.CalcularTotal()
    })
}
