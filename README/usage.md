To install the library, use the following command:

```shell
go get github.com/go-api-libs/convertkit/pkg/convertkit
```

### Authentication

`NewClient` reads the account's API secret from `CONVERTKIT_API_SECRET` and sends it as the `api_secret` query parameter. It fails when the variable is not set. `WithAPIKey` sets it in code instead. The secret is on the account's settings page; it works for every call that takes the API key too.

### Example 1: Every subscriber

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/convertkit/pkg/convertkit"
)

func main() {
	c, err := convertkit.NewClient()
	if err != nil {
		panic(err)
	}

	for page := 1; ; page++ {
		res, err := c.ListSubscribers(context.Background(), &convertkit.ListSubscribersParams{Page: &page})
		if err != nil {
			panic(err)
		}

		for _, s := range res.Subscribers {
			fmt.Println(s.ID, s.EmailAddress, s.State)
		}

		if page >= res.TotalPages {
			break
		}
	}
}
```

### Example 2: A scheduled broadcast

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/go-api-libs/convertkit/pkg/convertkit"
)

func main() {
	c, err := convertkit.NewClient()
	if err != nil {
		panic(err)
	}

	res, err := c.CreateBroadcast(context.Background(), convertkit.BroadcastAttributes{
		Subject: "Weekly Update",
		Content: "<p>Hello!</p>",
		SendAt:  time.Now().Add(24 * time.Hour),
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(res.Broadcast.ID)
}
```
