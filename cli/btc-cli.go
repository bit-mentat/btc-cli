package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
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

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	user := os.Getenv("USER")
	password := os.Getenv("PASSWORD")
	url := os.Getenv("URL")

	payload := RPCbody{
		Version: "1.0",
		Id:      "curlTest",
		Method:  "getmempoolinfo",
		Params:  []any{},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		log.Fatal(err)
	}

	body := bytes.NewBuffer(jsonData)

	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		log.Fatal(err)
	}

	req.SetBasicAuth(user, password)
	req.Header.Add("content-type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}

	defer resp.Body.Close()

	b, _ := io.ReadAll(resp.Body)

	var r RPCresponse
	if err := json.Unmarshal(b, &r); err != nil {
		log.Fatal(err)
	}

	var s string
	if err := json.Unmarshal(r.Result, &s); err == nil {
		log.Fatal(s)
	} else {
		var prettyJSON bytes.Buffer
		error := json.Indent(&prettyJSON, r.Result, "", "    ")
		if error != nil {
			log.Fatal(error)
		}
		fmt.Println(prettyJSON.String())
	}

}
