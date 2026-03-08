package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"time"
)

type Response struct {
    Data interface{} `json:"data"`
    Error string `json:"error,omitempty"`
}

type Function struct {
    CmdExe  string
    CmdArgs []string
}

func CreatePythonFunction(script string) *Function {
    return &Function{
        CmdExe: "python",
        CmdArgs: []string{ script },
    }
}

func (fn *Function) Invoke(payload interface{}, timeout time.Duration) (*Response, error) {
    ctx, cancel := context.WithTimeout(context.Background(), timeout*time.Second)
    defer cancel()

    cmd := exec.Command(fn.CmdExe, fn.CmdArgs...)
    stdin, err := cmd.StdinPipe()
    if err != nil {
        return nil, err
    }
    stdout, err := cmd.StdoutPipe()
    if err != nil {
        return nil, err
    }
    defer stdout.Close()

    cmd.Stderr = log.Writer()
    if err := cmd.Start(); err !=nil {
        return nil, err
    }
    defer func(){
        if cmd.Process != nil {
            if err := cmd.Process.Kill(); err != nil {
                log.Fatal(err)
            }
        }
    }()

    encoder := json.NewEncoder(stdin)
    if err := encoder.Encode(payload); err != nil {
        return nil, err
    }
    stdin.Close()

    done := make(chan *Response, 1)
    errChan := make(chan error, 1)
    go func() {
        var resp Response
        decoder := json.NewDecoder(stdout)
        if err := decoder.Decode(&resp); err != nil {
            errChan <- err
            return
        }
        done <- &resp
    }()

    select {
    case <- ctx.Done():
        return nil, ctx.Err()
    case err := <- errChan:
        return nil, err
    case resp := <- done:
        return resp, nil
    }
}

func main() {
    sample := CreatePythonFunction("./sample/function_app.py")

    http.HandleFunc("/invoke", func(w http.ResponseWriter, r *http.Request) {
        log.Println("Invocation")
        payload := map[string]interface{}{}

        if r.Body != nil && r.ContentLength > 0 {
            if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
                http.Error(w, fmt.Sprintln("ERROR: ", err.Error()), http.StatusBadRequest)
                return
            }
        }
        query := r.URL.Query()
        for key, values := range query {
            if len(values) == 1 {
                payload[key] = values[0]
            } else {
                payload[key] = values
            }
        }

        w.Header().Set("Content-Type", "application/json")
        resp, err := sample.Invoke(payload, 30)
        if err != nil {
            http.Error(w, fmt.Sprintln("ERROR: ", err.Error()), http.StatusBadRequest)
            return
        }
		json.NewEncoder(w).Encode(resp)
    })

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

