

👉👉👉 [English](./README_EN.md) 👈👈👈

## Descripción General

`go-cap` es la implementación en Go de [@cap.js/server](https://github.com/tiagorangel1/cap)  
`cap.js` es un conjunto de componentes de CAPTCHA basados en prueba de trabajo (PoW)  

> **Aviso**  
> Este paquete está implementado basándose en `@cap.js/server@2.0.0` y es compatible básicamente con sus versiones **2.0.0+**
> Este paquete depende internamente de `github.com/redis/go-redis/v9`, si se utiliza Redis se requiere la versión `v6.2.0` o superior  

> **Referencia**  
> Repositorio original de [Cap](https://github.com/tiagorangel1/cap)  
> [cap_go_server](https://github.com/samwafgo/cap_go_server) Otra implementación en Go  

## Inicio Rápido

Instalación en el proyecto  
```sh
go get github.com/ackcoder/go-cap
```

Uso en la lógica de negocio
```go
// Nota: La creación de la instancia generalmente se coloca en la capa de servicio o lógica
c := gocap.New()

challenge, err := c.CreateChallenge(context.Background())
fmt.Println("Prueba", challenge, err) //challenge: datos de desafío a devolver al componente del frontend
```

Ejemplo de servicio HTTP
```go
package main

import (
	"net/http"
	"fmt"

	gocap "github.com/ackcoder/go-cap"
)

func main() {
	c := gocap.New()

	http.HandleFunc("/challenge", c.HandleCreateChallenge())
	http.HandleFunc("/redeem", c.HandleRedeemChallenge())
	http.HandleFunc("/validate", c.HandleValidateToken())

    fmt.Println("go-cap server start...")
    http.ListenAndServe(":8099", nil)
}
```

## Uso

Opciones de configuración opcionales para la creación de instancias `gocap.New()`:

**WithStorage(storage Storage)**  
Configura un almacenamiento personalizado, por defecto es almacenamiento en memoria (implementado con sync.Map)  
Actualmente incluye una implementación de almacenamiento en Redis, solo se requiere Redis versión **v6.2.0** o superior.  
También puedes implementar la interfaz **Storage** por tu cuenta.  

**WithChallenge(count, size, difficulty int)**  
Configura la cantidad de desafíos (por defecto: 50), tamaño (por defecto: 32) y dificultad (por defecto: 4)  

**WithChallengeExpires(expires int)**  
Configura el tiempo de expiración del desafío, por defecto 10 minutos  

**WithTokenExpires(expires int)**  
Configura el tiempo de expiración del token de validación, por defecto 20 minutos  

**WithTokenVerifyOnce(isOnce bool)**  
Configura el número de verificaciones del token, por defecto es de un solo uso, se elimina después de compararse  

**WithLimiterParams(rps, burst int)**  
Configura los parámetros del limitador de tasa, por defecto 10 veces/segundo, ráfaga máxima de 50 veces.  
Solo toma efecto al llamar a los métodos Handlexxx, cada método Handlexxx calcula el límite de tasa de forma independiente  

## Licencia

Se utiliza la licencia Apache License 2.0 de referencia según el proyecto original, consulte el archivo [LICENSE](./LICENSE)
