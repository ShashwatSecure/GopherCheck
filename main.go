package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)


type Result struct {
	URL		string
	StatusCode	int
	ResponseTime	time.Duration
	Error		error
}
