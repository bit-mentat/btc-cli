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

type RPCresponse struct {
	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
	Id     string          `json:"id"`
}

func main() {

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

	var r RPCresponse
	if err := json.Unmarshal(b, &r); err != nil {
		fmt.Println(err)
	}

	var s string
	if err := json.Unmarshal(r.Result, &s); err == nil {
		fmt.Println(s)
	} else {
		var prettyJSON bytes.Buffer
		error := json.Indent(&prettyJSON, r.Result, "", "    ")
		if error != nil {
			fmt.Println(error)
		}
		fmt.Println(prettyJSON.String())
	}

}
