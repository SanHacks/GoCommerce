# GOLANG
<img width="1491" alt="Screenshot 2023-02-06 at 01 32 20" src="https://user-images.githubusercontent.com/13138647/216852292-fe989458-5833-43c7-8631-762b19ca528b.png">

Simple Golang Web Application with a MySQL Database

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
