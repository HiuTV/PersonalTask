// Copied into a temporary backend module by verify.py.
package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/HiuTV/PersonalTask/backend/internal/httpapi"
	"github.com/HiuTV/PersonalTask/backend/internal/memory"
	"github.com/HiuTV/PersonalTask/backend/internal/task"
)

func main() {
	s := httptest.NewServer(httpapi.New(task.Service{Store: memory.New()}))
	defer s.Close()
	url := s.URL + "/api/tasks"
	res, err := http.Post(url, "application/json", bytes.NewBufferString(`{"title":"Check WAN"}`))
	if err != nil {
		panic(err)
	}
	res.Body.Close()
	if res.StatusCode != 201 {
		panic(res.Status)
	}
	res, err = http.Get(url + "/1")
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		panic(res.Status)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		panic(err)
	}
	fmt.Print(string(body))
}
