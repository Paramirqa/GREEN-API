package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

type Request struct {
	IdInstance string `json:"idInstance"`
	ApiToken   string `json:"apiToken"`
	Phone      string `json:"phone"`
	Message    string `json:"message"`
	FileUrl    string `json:"fileUrl"`
}

func proxy(method string) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		var req Request
		json.NewDecoder(r.Body).Decode(&req)

		base := "https://api.green-api.com/waInstance" + req.IdInstance

		var url string
		var body []byte

		switch method {

		case "getSettings":
			url = base + "/getSettings/" + req.ApiToken

		case "getStateInstance":
			url = base + "/getStateInstance/" + req.ApiToken

		case "sendMessage":

			url = base + "/sendMessage/" + req.ApiToken

			body, _ = json.Marshal(map[string]string{
				"chatId":  req.Phone,
				"message": req.Message,
			})

		case "sendFileByUrl":

			url = base + "/sendFileByUrl/" + req.ApiToken

			body, _ = json.Marshal(map[string]string{
				"chatId":   req.Phone,
				"urlFile":  req.FileUrl,
				"fileName": "file",
			})
		}

		var resp *http.Response
		var err error

		if body != nil {
			resp, err = http.Post(url, "application/json", bytes.NewBuffer(body))
		} else {
			resp, err = http.Get(url)
		}

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		defer resp.Body.Close()

		data, _ := io.ReadAll(resp.Body)

		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	}
}

func main() {

	http.Handle("/", http.FileServer(http.Dir("./static")))

	http.HandleFunc("/getSettings", proxy("getSettings"))
	http.HandleFunc("/getStateInstance", proxy("getStateInstance"))
	http.HandleFunc("/sendMessage", proxy("sendMessage"))
	http.HandleFunc("/sendFileByUrl", proxy("sendFileByUrl"))

	http.ListenAndServe(":8080", nil)
}
