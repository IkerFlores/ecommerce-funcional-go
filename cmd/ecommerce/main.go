package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"

    "github.com/olekukonko/tablewriter"

    "github.com/ikerflores/ecommerce-funcional-go/pkg/carrito"
    "github.com/ikerflores/ecommerce-funcional-go/pkg/catalogo"
    "github.com/ikerflores/ecommerce-funcional-go/pkg/funcional"
    "github.com/ikerflores/ecommerce-funcional-go/pkg/ordenes"
    "github.com/ikerflores/ecommerce-funcional-go/pkg/precios"
)

func imprimirTabla(encabezados []string, filas []ordenes.Mostrable) {
    tabla := tablewriter.NewWriter(os.Stdout)
    tabla.SetHeader(encabezados)
    for _, f := range filas {
        tabla.Append(f.FilaTabla())
    }
    tabla.Render()
}

func leerTexto(scanner *bufio.Scanner, mensaje string) string {
    fmt.Print(mensaje)
    scanner.Scan()
    return strings.TrimSpace(scanner.Text())
}

func main() {
    scanner := bufio.NewScanner(os.Stdin)

    p1, _ := catalogo.NuevoProducto("SKU-01", "Laptop Lenovo IdeaPad", "Computadores", 750.00, 5)
    p2, _ := catalogo.NuevoProducto("SKU-02", "Mouse Logitech G203", "Perifericos", 32.50, 12)
    p3, _ := catalogo.NuevoProducto("SKU-03", "Teclado Mecanico Redragon", "Perifericos", 58.00, 8)
    p4, _ := catalogo.NuevoProducto("SKU-04", "Monitor Samsung 24\"", "Monitores", 185.00, 4)

    inv := catalogo.NuevoCatalogo([]catalogo.Producto{p1, p2, p3, p4})
    miCarrito := carrito.NuevoCarrito()
    historialOrdenes := make([]ordenes.Orden, 0)

    for {
        fmt.Println("\n=== SISTEMA DE GESTION E-COMMERCE (GO FUNCIONAL) ===")
        fmt.Println("1. Ver catalogo de productos")
        fmt.Println("2. Filtrar productos por precio maximo (Funcion pura Filtrar)")
        fmt.Println("3. Agregar producto al carrito")
        fmt.Println("4. Ver carrito actual")
        fmt.Println("5. Confirmar compra y generar Orden (Descuento + 15% IVA)")
        fmt.Println("6. Ver ordenes y avanzar estado")
        fmt.Println("0. Salir")

        opcion := leerTexto(scanner, "Seleccione una opcion: ")

        switch opcion {
        case "1":
            productos := inv.Todos()
            mostrables := funcional.Mapear(productos, func(p catalogo.Producto) ordenes.Mostrable { return p })
            imprimirTabla([]string{"SKU", "Producto", "Categoria", "Precio", "Stock"}, mostrables)

        case "2":
            txtPrecio := leerTexto(scanner, "Ingrese precio maximo ($): ")
            maxPrecio, err := strconv.ParseFloat(txtPrecio, 64)
            if err != nil || maxPrecio <= 0 {
                fmt.Println("[ERROR] Debe ingresar un numero valido mayor a 0.")
                continue
            }
            filtrados := funcional.Filtrar(inv.Todos(), func(p catalogo.Producto) bool {
                return p.Precio() <= maxPrecio
            })
            if len(filtrados) == 0 {
                fmt.Println("No hay productos por debajo de ese precio.")
                continue
            }
            mostrables := funcional.Mapear(filtrados, func(p catalogo.Producto) ordenes.Mostrable { return p })
            imprimirTabla([]string{"SKU", "Producto", "Categoria", "Precio", "Stock"}, mostrables)

        case "3":
            sku := leerTexto(scanner, "Ingrese el SKU del producto (ej. SKU-01): ")
            prod, err := inv.BuscarPorSKU(sku)
            if err != nil {
                fmt.Println("[ERROR]", err)
                continue
            }
            txtCant := leerTexto(scanner, "Ingrese cantidad: ")
            cant, err := strconv.Atoi(txtCant)
            if err != nil {
                fmt.Println("[ERROR] La cantidad debe ser un numero entero.")
                continue
            }
            nuevoCarrito, err := miCarrito.Agregar(prod, cant)
            if err != nil {
                fmt.Println("[ERROR]", err)
                continue
            }
            miCarrito = nuevoCarrito
            fmt.Printf("Agregado: %s (x%d). Subtotal actual: $%.2f\n", prod.Nombre(), cant, miCarrito.CalcularTotal())

        case "4":
            if miCarrito.EstaVacio() {
                fmt.Println("El carrito esta vacio.")
                continue
            }
            mostrables := funcional.Mapear(miCarrito.Items(), func(i carrito.ItemCarrito) ordenes.Mostrable { return i })
            imprimirTabla([]string{"SKU", "Producto", "Cant.", "P. Unit", "Subtotal"}, mostrables)
            fmt.Printf("Subtotal acumulado (Reducir): $%.2f\n", miCarrito.CalcularTotal())

        case "5":
            if miCarrito.EstaVacio() {
                fmt.Println("[ERROR] No puedes generar una orden con el carrito vacio.")
                continue
            }
            txtDesc := leerTexto(scanner, "Porcentaje de descuento (0 a 50): ")
            desc, err := strconv.ParseFloat(txtDesc, 64)
            if err != nil {
                fmt.Println("[ERROR] Porcentaje invalido.")
                continue
            }
            fmt.Printf("Metodos disponibles: %v\n", precios.MetodosPago)
            metodo := leerTexto(scanner, "Ingrese metodo de pago: ")

            detalle, err := precios.CalcularDesglose(miCarrito.CalcularTotal(), desc, metodo)
            if err != nil {
                fmt.Println("[ERROR]", err)
                continue
            }

            orden, err := ordenes.NuevaOrden(miCarrito.Items(), detalle)
            if err != nil {
                fmt.Println("[ERROR]", err)
                continue
            }

            for _, item := range miCarrito.Items() {
                if err := inv.DescontarStock(item.Producto().SKU(), item.Cantidad()); err != nil {
                    fmt.Println("[ERROR CRITICO STOCK]", err)
                }
            }

            historialOrdenes = append(historialOrdenes, orden)
            miCarrito = carrito.NuevoCarrito()
            fmt.Printf("Orden %s creada exitosamente. Total pagado (con 15%% IVA): $%.2f\n", orden.ID(), orden.CalcularTotal())

        case "6":
            if len(historialOrdenes) == 0 {
                fmt.Println("Aun no hay ordenes registradas.")
                continue
            }
            mostrables := funcional.Mapear(historialOrdenes, func(o ordenes.Orden) ordenes.Mostrable { return o })
            imprimirTabla([]string{"ID", "Fecha", "Subtotal", "Descuento", "IVA 15%", "Total", "Pago", "Estado"}, mostrables)

            avanzar := leerTexto(scanner, "Deseas avanzar el estado de una orden? (s/n): ")
            if strings.EqualFold(avanzar, "s") {
                idBuscar := leerTexto(scanner, "Ingresa el ID de la orden: ")
                encontrada := false
                for i := range historialOrdenes {
                    if historialOrdenes[i].ID() == idBuscar {
                        encontrada = true
                        if err := historialOrdenes[i].AvanzarEstado(); err != nil {
                            fmt.Println("[ERROR]", err)
                        } else {
                            fmt.Printf("Orden %s actualizada a estado: %s\n", historialOrdenes[i].ID(), historialOrdenes[i].Estado())
                        }
                        break
                    }
                }
                if !encontrada {
                    fmt.Println("[ERROR] No se encontro una orden con ese ID.")
                }
            }

        case "0":
            fmt.Println("Saliendo del sistema...")
            return

        default:
            fmt.Println("[ERROR] Opcion no valida.")
        }
    }
}
