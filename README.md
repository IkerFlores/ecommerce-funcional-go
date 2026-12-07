# Sistema de Gestion E-Commerce en Go (Programacion Funcional y POO)

Sistema de consola desarrollado en Go orientado a la venta de articulos tecnologicos, aplicando estructuras de datos (Unidades 1 y 2) y principios de encapsulacion, interfaces y manejo de errores (Unidad 3).

## Arquitectura y Documentacion de Clases (Structs)

| Paquete | Estructura (Struct) | Estructuras de Datos (U1) y Funcional (U2) | Uso y Encapsulacion (U3) |
| :--- | :--- | :--- | :--- |
| pkg/funcional | Funciones genericas | Filtrar, Mapear, Reducir | Operaciones puras que devuelven nuevos slices sin mutar los datos originales. |
| pkg/catalogo | Producto, Catalogo | []Producto (slice) + map[string]Producto por SKU | Campos privados (sku, nombre, precio, stock), constructor validado NuevoProducto y getters. |
| pkg/carrito | ItemCarrito, Carrito | []ItemCarrito + map[string]int de cantidades | Agregar crea una nueva copia del carrito validando disponibilidad de stock. |
| pkg/precios | DetallePrecio | Array fijo [4]string (MetodosPago) | Valida metodos de pago, aplica descuentos (0%-50%) y calcula el 15% de IVA. |
| pkg/ordenes | Orden | Array fijo [3]string (EstadosOrden) + google/uuid | Implementa la interfaz Mostrable, genera ID unico y controla la transicion Pendiente -> Pagada -> Enviada. |

## Ejecucion del Proyecto

Comandos de ejecucion: go mod tidy && go run ./cmd/ecommerce
