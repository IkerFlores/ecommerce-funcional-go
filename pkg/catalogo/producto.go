package catalogo

import (
    "errors"
    "fmt"
    "strings"
)

var (
    ErrSKUInvalido          = errors.New("el código SKU no puede estar vacío")
    ErrNombreInvalido       = errors.New("el nombre del producto es obligatorio")
    ErrPrecioInvalido       = errors.New("el precio debe ser mayor a $0")
    ErrStockNegativo        = errors.New("el stock no puede ser negativo")
    ErrStockInsuficiente    = errors.New("stock insuficiente para la cantidad solicitada")
    ErrProductoNoEncontrado = errors.New("no existe ningún producto con ese SKU")
)

// Producto encapsula los datos del artículo (campos en minúscula = privados).
type Producto struct {
    sku       string
    nombre    string
    categoria string
    precio    float64
    stock     int
}

// NuevoProducto valida los datos antes de construir la instancia encapsulada.
func NuevoProducto(sku, nombre, categoria string, precio float64, stock int) (Producto, error) {
    skuLimpio := strings.TrimSpace(strings.ToUpper(sku))
    if skuLimpio == "" {
        return Producto{}, ErrSKUInvalido
    }
    if strings.TrimSpace(nombre) == "" {
        return Producto{}, ErrNombreInvalido
    }
    if precio <= 0 {
        return Producto{}, fmt.Errorf("%w (valor recibido: %.2f)", ErrPrecioInvalido, precio)
    }
    if stock < 0 {
        return Producto{}, fmt.Errorf("%w (valor recibido: %d)", ErrStockNegativo, stock)
    }

    return Producto{
        sku:       skuLimpio,
        nombre:    strings.TrimSpace(nombre),
        categoria: strings.TrimSpace(categoria),
        precio:    precio,
        stock:     stock,
    }, nil
}

func (p Producto) SKU() string       { return p.sku }
func (p Producto) Nombre() string    { return p.nombre }
func (p Producto) Categoria() string { return p.categoria }
func (p Producto) Precio() float64   { return p.precio }
func (p Producto) Stock() int        { return p.stock }

// ConStockDescontado retorna una copia inmutable con el stock reducido.
func (p Producto) ConStockDescontado(cantidad int) (Producto, error) {
    if cantidad <= 0 {
        return Producto{}, errors.New("la cantidad debe ser mayor a 0")
    }
    if cantidad > p.stock {
        return Producto{}, fmt.Errorf("%w (disponible: %d, pedido: %d)", ErrStockInsuficiente, p.stock, cantidad)
    }
    copia := p
    copia.stock -= cantidad
    return copia, nil
}

// FilaTabla implementa la interfaz Mostrable.
func (p Producto) FilaTabla() []string {
    return []string{
        p.sku,
        p.nombre,
        p.categoria,
        fmt.Sprintf("$%.2f", p.precio),
        fmt.Sprintf("%d unid.", p.stock),
    }
}

// Catalogo combina un slice (lista ordenada) y un map por SKU (búsqueda rápida).
type Catalogo struct {
    lista  []Producto
    indice map[string]Producto
}

func NuevoCatalogo(productos []Producto) *Catalogo {
    c := &Catalogo{
        lista:  make([]Producto, 0, len(productos)),
        indice: make(map[string]Producto, len(productos)),
    }
    for _, p := range productos {
        c.lista = append(c.lista, p)
        c.indice[p.SKU()] = p
    }
    return c
}

func (c *Catalogo) Todos() []Producto {
    copia := make([]Producto, len(c.lista))
    copy(copia, c.lista)
    return copia
}

func (c *Catalogo) BuscarPorSKU(sku string) (Producto, error) {
    clave := strings.TrimSpace(strings.ToUpper(sku))
    prod, existe := c.indice[clave]
    if !existe {
        return Producto{}, fmt.Errorf("%w: %s", ErrProductoNoEncontrado, clave)
    }
    return prod, nil
}

func (c *Catalogo) DescontarStock(sku string, cantidad int) error {
    prod, err := c.BuscarPorSKU(sku)
    if err != nil {
        return err
    }
    actualizado, err := prod.ConStockDescontado(cantidad)
    if err != nil {
        return err
    }
    c.indice[actualizado.SKU()] = actualizado
    for i, item := range c.lista {
        if item.SKU() == actualizado.SKU() {
            c.lista[i] = actualizado
            break
        }
    }
    return nil
}
