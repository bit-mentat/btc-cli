package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type RPCbody struct {
	Version string `json:"jsonrpc"`
	Id      string `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

func main() {

	//bytesObj := []byte(`{"jsonrpc":"1.0","id":"curltest","method":"getmempoolinfo","params":[]}`)
	//body := bytes.NewBuffer(bytesObj)

	payload := RPCbody{
		Version: "1.0",
		Id:      "curlTest",
		Method:  "help",
		Params:  []any{},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		fmt.Println(err)
	}

	body := bytes.NewBuffer(jsonData)

	req, err := http.NewRequest("POST", "url", body)
	if err != nil {
		fmt.Println(err)
	}

	req.SetBasicAuth("user", "password")
	req.Header.Add("content-type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println(err)
	}

	defer resp.Body.Close()

	b, _ := io.ReadAll(resp.Body)

	var prettyJSON bytes.Buffer

	error := json.Indent(&prettyJSON, b, "", "    ")
	if error != nil {
		fmt.Println(error)
	}

	fmt.Println(prettyJSON.String())

}
