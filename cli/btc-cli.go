package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
)

func main() {

	bytesObj := []byte(`"jsonrpc":"1.0","id":"curltest","method":"getmempoolinfo","params":[]`)
	body := bytes.NewBuffer(bytesObj)

	req, err := http.NewRequest("POST", "http://192.168.1.157:8332/", body)
	if err != nil {
		fmt.Println(err)
	}

	req.SetBasicAuth("usr", "password")
	req.Header.Add("content-type", "text/plain")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println(err)
	}

	defer resp.Body.Close()

	b, _ := io.ReadAll(resp.Body)

	fmt.Println(resp.Status)
	fmt.Println(string(b))

}
