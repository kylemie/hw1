package main

import (
	"context"
	"fmt"
	"hw1/http"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	stringResponse := os.Args[1:]
	defaultTime := 15
	if stringResponse[0] == "-t" || stringResponse[0] == "--timeout" {
		t, err := strconv.Atoi(stringResponse[1])
		if err != nil || t < 0 {
			log.Println("Неверное время")
		} else {
			defaultTime = t
		}
		stringResponse = stringResponse[2:]
	}
	if len(stringResponse) == 0 {
		fmt.Println("Не указаны URL")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(defaultTime)*time.Second)
	if stringResponse[0] == "-h" || stringResponse[0] == "--help" {
		fmt.Println("Usage: hedgedcurl [-t timeout] url1 url2 ...")
		fmt.Println("Example: hedgedcurl -t 5 https://example.com https://example.org")
		return
	} else {
		ch := http.GetResponse(ctx, stringResponse)
		flag := false
		for res := range ch {
			if res.Err == "" {
				flag = true
				fmt.Print(res.Resp.Status, "\n", res.Url, "\n")
				for k, v := range res.Resp.Header {
					fmt.Printf("%s: %s\n", k, strings.Join(v, ","))
				}
				body, err := io.ReadAll(res.Resp.Body)
				if err != nil {
					fmt.Println("Ошибка чтения тела", err)
				} else {
					fmt.Println(string(body))
				}
				res.Resp.Body.Close()
				cancel()
				break
			}
		}
		if !flag {
			fmt.Println("Все запросы завершились с ошибкой")
			os.Exit(228)
		}
	}

}
