package helper

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

func AuthenticateOdoo(hostAddress string) (string, error) {
	type request struct {
		JsonRpc string `json:"jsonrpc"`
		Params  struct {
			Db       string `json:"db"`
			Login    string `json:"login"`
			Password string `json:"password"`
		} `json:"params"`
	}

	odooDB := os.Getenv("ODOO_DB")
	odooUser := os.Getenv("ODOO_USER")
	odooPassword := os.Getenv("ODOO_PASSWORD")

	data := request{}
	data.JsonRpc = "2.0"
	data.Params.Db = odooDB
	data.Params.Login = odooUser
	data.Params.Password = odooPassword

	req, _ := json.Marshal(data)

	exReq, err := http.NewRequest("POST", hostAddress, bytes.NewReader(req))
	if err != nil {
		return "", err
	}

	exReq.Header.Add("Content-Type", "application/json")

	tr := &http.Transport{
		// Konfigurasi TLS
		TLSClientConfig: &tls.Config{
			// Ini adalah baris kunci untuk mematikan verifikasi sertifikat
			InsecureSkipVerify: true,
		},
	}

	client := &http.Client{
		Timeout:   60 * time.Second,
		Transport: tr,
	}
	response, err := client.Do(exReq)
	if err != nil {
		return "", err
	}

	defer response.Body.Close()

	var session_id string
	cookie := response.Cookies()
	for _, c := range cookie {
		if c.Name == "session_id" {
			session_id = c.Value
		}
	}

	return session_id, nil
}

func SendToOdoo(hostAddress, name, categ, trxType, hostName, data string) error {

	type Body struct {
		Categ           string      `json:"categ"`
		Name            string      `json:"name"`
		TransactionType string      `json:"transaction_type"`
		Host            string      `json:"host"`
		Data            interface{} `json:"data"`
	}

	type sendOdoo struct {
		Model  string                 `json:"model"`
		Values map[string]interface{} `json:"values"`
	}

	send := sendOdoo{
		Model: "iid.api.manage",
		Values: map[string]interface{}{
			name: map[string]interface{}{
				"categ": categ,
				"body": Body{
					Categ:           categ,
					Name:            name,
					TransactionType: trxType,
					Host:            hostName,
					Data:            data,
				},
			},
		},
	}

	reqOdoo, _ := json.Marshal(send)
	fmt.Println("request to odoo" + string(reqOdoo))

	exReqOdoo, err := http.NewRequest("POST", hostAddress, bytes.NewReader(reqOdoo))
	if err != nil {
		return err
	}

	exReqOdoo.Header.Add("Content-Type", "application/json")
	// exReqOdoo.Header.Add("Cookie", "session_id="+session_id)
	// cookie := http.Cookie{}
	// cookie.Name = "session_id"
	// cookie.Value = session_id
	// exReqOdoo.AddCookie(&cookie)
	tr := &http.Transport{
		// Konfigurasi TLS
		TLSClientConfig: &tls.Config{
			// Ini adalah baris kunci untuk mematikan verifikasi sertifikat
			InsecureSkipVerify: true,
		},
	}

	clientOdoo := &http.Client{
		Timeout:   60 * time.Second,
		Transport: tr,
	}
	respOdoo, err := clientOdoo.Do(exReqOdoo)
	if err != nil {
		return err
	}

	defer respOdoo.Body.Close()

	responseByte, _ := io.ReadAll(respOdoo.Body)

	fmt.Println("response from odoo: " + string(responseByte))

	if strings.Contains(string(responseByte), "error") || strings.Contains(string(responseByte), "ERROR") || strings.Contains(string(responseByte), "Error") {
		return fmt.Errorf("%s", string(responseByte))
	}

	// currentTime := time.Now()
	// gmtFormat := "20060102"
	// dateString := currentTime.Format(gmtFormat)
	// filename := fmt.Sprintf("log/odoo_response_%s.log", dateString)
	// file, err := os.OpenFile(filename, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)

	// if err != nil {
	// 	return err
	// }
	// defer file.Close()

	// currentTime = time.Now()
	// gmtFormat = "15:04:05"
	// dateString = currentTime.Format(gmtFormat)
	// logRequest := fmt.Sprintf("[%s] - %s\n\n", dateString, string(responseByte))
	// file.WriteString(logRequest)

	return nil
}

var trxJournalCache = struct {
	sync.RWMutex
	records map[string]string
}{records: make(map[string]string)}

func CheckCodeTrxJournal(code, hostAddress string) (string, error) {
	err := refreshTrxJournalCache(hostAddress)
	return trxJournalCodeResult(code, err)
}

func refreshTrxJournalCache(hostAddress string) error {
	payload := map[string]interface{}{
		"model":  "iid.transaction.journal",
		"fields": []string{"code", "name"},
	}

	reqOdoo, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	exReqOdoo, err := http.NewRequest("GET", hostAddress, bytes.NewReader(reqOdoo))
	if err != nil {
		return err
	}
	exReqOdoo.Header.Set("Content-Type", "application/json")

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
	}
	clientOdoo := &http.Client{
		Timeout:   60 * time.Second,
		Transport: tr,
	}
	defer clientOdoo.CloseIdleConnections()

	respOdoo, err := clientOdoo.Do(exReqOdoo)
	if err != nil {
		return err
	}
	defer respOdoo.Body.Close()

	if respOdoo.StatusCode < http.StatusOK || respOdoo.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("odoo returned HTTP status %s", respOdoo.Status)
	}

	var response struct {
		Result []json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(respOdoo.Body).Decode(&response); err != nil {
		return err
	}
	if len(response.Result) == 0 {
		return errors.New("odoo returned an invalid transaction journal response")
	}

	var result struct {
		Status  string `json:"status"`
		Records *[]struct {
			Code string `json:"code"`
			Name string `json:"name"`
		} `json:"records"`
	}
	if err := json.Unmarshal(response.Result[0], &result); err != nil {
		return err
	}
	if result.Status != "success" || result.Records == nil {
		return errors.New("odoo returned an invalid transaction journal response")
	}

	records := make(map[string]string, len(*result.Records))
	for _, record := range *result.Records {
		if record.Code != "" && record.Name != "" {
			records[record.Code] = record.Name
		}
	}
	if len(records) > 0 {
		trxJournalCache.Lock()
		trxJournalCache.records = records
		trxJournalCache.Unlock()
	}
	return nil
}

func trxJournalCodeResult(code string, fetchErr error) (string, error) {
	trxJournalCache.RLock()
	_, found := trxJournalCache.records[code]
	hasCache := len(trxJournalCache.records) > 0
	trxJournalCache.RUnlock()

	if fetchErr != nil && !hasCache {
		return "error", fetchErr
	}
	if found {
		return "ok", nil
	}
	return "error", nil
}

func CheckNameTrxJournal(name, hostAddress string) (string, error) {
	fetchErr := refreshTrxJournalCache(hostAddress)

	trxJournalCache.RLock()
	var code string
	for cachedCode, cachedName := range trxJournalCache.records {
		if cachedName == name {
			code = cachedCode
			break
		}
	}
	hasCache := len(trxJournalCache.records) > 0
	trxJournalCache.RUnlock()

	if fetchErr != nil && !hasCache {
		return "error", fetchErr
	}
	if code != "" {
		return code, nil
	}
	if fetchErr != nil {
		return "error", nil
	}
	return "error", errors.New("nothing")
}
