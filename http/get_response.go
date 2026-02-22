package http

import (
	"context"
	"net/http"
	"sync"
)

type Response struct {
	Resp *http.Response
	Err  string
	Url  string
}

func GetResponse(ctx context.Context, url []string) chan Response {
	ch := make(chan Response)
	wg := sync.WaitGroup{}
	for i := 0; i < len(url); i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var r Response
			req, err := http.NewRequestWithContext(ctx, "GET", url[i], nil)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				r = Response{Resp: nil, Err: err.Error(), Url: url[i]}
			} else {
				r = Response{Resp: resp, Err: "", Url: url[i]}
			}
			select {
			case <-ctx.Done():
				return
			case ch <- r:
				return
			}

		}(i)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()
	return ch
}
