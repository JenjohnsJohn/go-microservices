package main

import (
    "testing"
    "context"
)

func TestBudget(t *testing.T) {
    calls:=0
    fetch:=func(context.Context,string)(int,error){ calls++; return 0,ErrUnavailable }
    ctx,cancel:=context.WithCancel(context.Background())
    defer cancel()
    if _,err:=ReadStock(ctx,"",2,fetch);err!=ErrInput || calls!=0 { t.Fatal("input") }
    if _,err:=ReadStock(ctx,"A",2,fetch);err!=ErrUnavailable || calls!=2 { t.Fatal("budget") }
    cancel()
    if _,err:=ReadStock(ctx,"A",3,fetch);err!=context.Canceled || calls!=2 { t.Fatal("cancel") }
}
