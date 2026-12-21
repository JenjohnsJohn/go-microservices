package main

import (
    "context"
    "errors"
    "fmt"
)

var ErrUnavailable = errors.New("inventory unavailable")
var ErrInput = errors.New("invalid request")

type Fetch func(context.Context, string) (int,error)

func ReadStock(ctx context.Context, sku string, attempts int, fetch Fetch) (int,error) {
    if sku == "" || attempts < 1 || attempts > 3 || fetch == nil { return 0,ErrInput }
    for i:=0; i<attempts; i++ {
        if err:=ctx.Err(); err!=nil { return 0,err }
        count, err := fetch(ctx,sku)
        if err == nil { return count,nil }
        if !errors.Is(err,ErrUnavailable) { return 0,err }
    }
    return 0,ErrUnavailable
}

func main() {
    calls:=0
    fmt.Println(ReadStock(context.Background(),"A",2,func(context.Context,string)(int,error){
        calls++
        if calls==1 { return 0,ErrUnavailable }
        return 12,nil
    }))
}
