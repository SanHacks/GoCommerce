# GOLANG

Simple Golang Web Application with a MySQL Database

NOTE: This was built as part of my learnings, there is still a lot to add and explore, API wise.

### External Libraries Used:
* bootstrap 5
* fontawesome 5
* Go SDK 1.19.4

## Project Structure
```
    .
    ├── Controllers
    │   ├── APICALLS.go
    │   ├── apiResponses.go
    │   ├── platformTypes.go
    │   └── Server.go
    ├── Models
    │   ├── APICALLS.go
    │   ├── apiResponses.go
    │   └── platformTypes.go
    ├── Platform
    │   ├── APICALLS.go
    │   ├── apiResponses.go
    │   ├── platformTypes.go
    │   └── Server.go
    ├── README.md
    ├── Server
    │   ├── APICALLS.go
    │   ├── apiResponses.go
    │   ├── platformTypes.go
    │   └── Server.go
    ├── Views
    │   ├── index.html
    │   ├── login.html
    │   ├── register.html
    │   └── user.html
    └── main.go
```
## Platform Requirements
```
    import (
    "database/sql"
    "fmt"
    _ "github.com/go-sql-driver/mysql"
    "github.com/gorilla/mux"
    _ "go/ast"
    _ "go/types"
    "log"
    "net/http"
    "os"
        )
    ```
