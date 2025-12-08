## Overview

`go-cap` is a Go implementation of [@cap.js/server](https://github.com/tiagorangel1/cap)  
`cap.js` is a proof-of-work (PoW) CAPTCHA component  

> **Notice**  
> This package is based on `@cap.js/server@2.0.0` and is compatible with version **2.0.0+**  
> This package internally depends on `github.com/redis/go-redis/v9`, requiring Redis version **v6.2.0+** if using Redis  

> **Reference**  
> [Cap](https://github.com/tiagorangel1/cap) 👉 original repository  
> [cap_go_server](https://github.com/samwafgo/cap_go_server) 👉 another Go implementation  

## Quick Start

Add to your project  
```sh
go get github.com/ackcoder/go-cap
```

Use in files  
```go
c := gocap.New()

challenge, err := c.CreateChallenge(context.Background())
fmt.Println("test:", challenge, err) //challenge: use to be returned to frontend component
```

HTTP server example  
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
    fmt.Println("go-cap 服务器启动中...")
    
    http.ListenAndServe(":8099", nil)
}
```

## Usage

Optional configuration parameters for creating instance with `gocap.New()`:

**WithStorage(storage Storage)**  
Configure custom storage, default is in-memory storage (sync.Map implementation)  
Currently includes Redis storage implementation, only requires Redis **v6.2.0+**  
You can also implement the **Storage** interface yourself  

**WithChallenge(count, size, difficulty int)**  
Configure challenge count (default: 50), size (default: 32), difficulty (default: 4)  

**WithChallengeExpires(expires int)**  
Configure challenge expiration time, default 10 minutes  

**WithTokenExpires(expires int)**  
Configure token expiration time, default 20 minutes  

**WithTokenVerifyOnce(isOnce bool)**  
Configure token verification count, default one-time, deleted after verification  

**WithLimiterParams(rps, burst int)**  
Configure rate limiter parameters, default 10 requests/second, max burst 50  
Only effective when Handlexxx methods are called, each Handlexxx method calculates rate limiting independently  

## License

Referencing the original project using Apache License 2.0, please see [LICENSE](./LICENSE) file
