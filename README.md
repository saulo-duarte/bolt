# ⚡ Bold - Mini Framework Web

<img alt="bold" src="docs/images/logo.png" height="200" >

O **Bold** é um mini framework web minimalista e extremamente performático construído inteiramente em **Go puro**. Ele utiliza uma estrutura de **Radix Tree** para roteamento eficiente e oferece suporte nativo a middlewares, grupos de rotas e manipulação simplificada de JSON.

## 🚀 Funcionalidades

- **Go Puro**: Sem dependências externas pesadas.
- **Roteamento via Radix Tree**: Busca de rotas otimizada e eficiente.
- **Middlewares**: Suporte a fluxo de execução em cascata com `Next()`.
- **Logger e Recovery**: Middlewares padrão inclusos para monitoramento e estabilidade.
- **Grupos de Rotas**: Organize suas APIs com prefixos e middlewares específicos por grupo.
- **HandlerFunc Flexível**: Compatível com o padrão de mercado, facilitando a migração e uso.
- **Contexto Otimizado**: Pool de contextos para reduzir o uso de memória (GC).

## 📦 Instalação

```bash
go get github.com/saulo-duarte/bolt
```

## 🛠️ Exemplo de Uso

```go
package main

import (
    "net/http"
    "github.com/saulo-duarte/bolt"
)

func main() {
    r := bolt.New()

    // Middleware global Logger e Recovery já vêm por padrão

    r.GET("/", func(c *bolt.Context) {
        c.JSON(http.StatusOK, map[string]string{
            "message": "Bem-vindo ao Bold!",
        })
    })

    // Rota com parâmetro dinâmico
    r.GET("/hello/:name", func(c *bolt.Context) {
        name := c.Params.Get("name")
        c.JSON(http.StatusOK, map[string]string{
            "message": "Olá, " + name,
        })
    })

    // Grupo de rotas
    api := r.Group("/api")
    {
        api.GET("/ping", func(c *bolt.Context) {
            c.JSON(http.StatusOK, map[string]string{"result": "pong"})
        })
    }

    r.Run(":8080")
}
```

## 🏗️ Estrutura do Framework

### 🌳 Roteamento (Radix Tree)
O Bold utiliza uma árvore de prefixos (Radix Tree) para gerenciar as rotas. Isso permite que a busca por handlers seja feita de forma extremamente rápida, mesmo em aplicações com centenas de rotas e parâmetros dinâmicos (`:param` ou `*wildcard`).

### 🧩 Middlewares
Os middlewares no Bold podem ser aplicados globalmente ou em grupos específicos. Eles utilizam o método `c.Next()` para controlar o fluxo de execução.

```go
func CustomMiddleware() bolt.HandlerFunc {
    return func(c *bolt.Context) {
        // Lógica antes da requisição
        c.Next()
        // Lógica depois da requisição
    }
}
```

### 📝 Logger Padrão
O Bold já vem com um Logger formatado que exibe:
- Data/Hora
- Latência da requisição
- Método HTTP
- Path acessado

### 🛡️ Recovery
O middleware de `Recovery` garante que sua aplicação não caia em caso de um `panic` inesperado, recuperando a execução, logando o stack trace e retornando um erro `500 Internal Server Error` de forma segura.

## 📄 Licença
Distribuído sob a licença MIT.
