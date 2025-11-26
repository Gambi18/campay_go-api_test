package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type PaymentRequest struct {
	Amount      int	`json:"amount"`
	PhoneNumber string `json:"from"`
	Description string `json:"description"`
	ExternalRef string `json:"external_reference"`
}

type PaymentResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func run() error {
	if _, err := os.Stat(".env"); err == nil {
		err = godotenv.Load(".env")
		if err != nil {
			return fmt.Errorf("error loading .env file: %v", err)
		}
	}

	apikey := os.Getenv("API_KEY")
	if apikey == "" {
		return fmt.Errorf("API_KEY not set in environment")
	}

	url := os.Getenv("URL")
	if url == "" {
		return fmt.Errorf("URL not set in environment")
	}

	fmt.Println("API Key loaded successfully")

	var req PaymentRequest
	if err := payment(&req, apikey, url); err != nil {
		return err
	}

	return nil
}

func payment(req *PaymentRequest, apikey, urlStr string) error {
	fmt.Println("Enter Mobile Money number (e.g. 670123456 or 699876543):")
	var input string
	fmt.Scanln(&input)

	normalized, err := normalizeCameroonNumber(input)
	if err != nil {
		return fmt.Errorf("invalid phone number: %v", err)
	}
	req.PhoneNumber = normalized
	fmt.Printf("Using: %s\n", req.PhoneNumber)
	phone := req.PhoneNumber

	fmt.Println("Enter Amount (XAF):")
	var amtStr string
	fmt.Scanln(&amtStr)
	amount, err := strconv.Atoi(strings.TrimSpace(amtStr))
	if err != nil || amount <= 0 {
		return fmt.Errorf("invalid amount")
	}
	req.Amount = amount

	fmt.Println("Enter Description:")
	fmt.Scanln(&req.Description)
	description := req.Description
                               // Central African CFA franc
	req.ExternalRef = "1234567890"


	reqBody := PaymentRequest{
		PhoneNumber: phone,
		Amount:      amount,
		Description: description,
	}

	// Debug: show exactly what we're sending
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Fatal("Failed to encode JSON:", err)
	}

	httpReq, err := http.NewRequest("POST", urlStr, strings.NewReader(string(jsonData)))
	if err != nil {
		log.Fatal("Failed to create HTTP request:", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Token "+apikey) // Most Cameroonian aggregators use "Token "

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("\nStatus:", resp.Status)
	fmt.Println("Response Body:", string(body))

	if resp.StatusCode >= 400 {
		return fmt.Errorf("API error %d", resp.StatusCode)
	}

	return nil
}

func normalizeCameroonNumber(input string) (string, error) {
	// Remove everything except digits
	digits := strings.Map(func(r rune) rune {       
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, input)

	switch {
	case len(digits) == 9 && (strings.HasPrefix(digits, "6")):
		// User entered 670123456 or 699876543
		if isValidCameroonPrefix(digits) {
			return "237" + digits, nil
		}

	case len(digits) == 12 && strings.HasPrefix(digits, "2376"):
		// Already in international format
		if isValidCameroonPrefix(digits[3:]) {
			return digits, nil
		}

	case strings.HasPrefix(digits, "237") && len(digits) == 12:
		return digits, nil

	case strings.HasPrefix(digits, "+237") && len(digits) == 13:
		candidate := digits[1:]
		if isValidCameroonPrefix(candidate[3:]) {
			return candidate, nil
		}
	}

	return "", fmt.Errorf("invalid Cameroon number. Use 9 digits starting with 6 (e.g. 670123456 or 699876543)")
}

func isValidCameroonPrefix(nineDigits string) bool {
	if len(nineDigits) != 9 {
		return false
	}
	prefix := nineDigits[:3]
	// MTN
	if prefix >= "670" && prefix <= "679" {
		return true
	}
	if prefix >= "650" && prefix <= "659" {
		return true
	}
	// Orange
	if prefix >= "690" && prefix <= "699" {
		return true
	}
	return false
}

func main() {
	err := run()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}