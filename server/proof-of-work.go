package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	//"log"
	"net/http"
	"time"
	"io"
	"encoding/base64"
)

type Puzzle struct {
	Challenge string `json:"challenge"`
	Solution uint64 `json:"solution"`
	Expires int64 `json:"expires"`
}

var secret = []byte("random")

func challengePayload(timestamp int64) (challenge []byte) {
	payload := fmt.Sprintf("%d", timestamp)
	//println(payload)
	mac := hmac.New(sha256.New, secret)
	//fmt.Print("mac: ", mac)
	mac.Write([]byte(payload))
	challenge = mac.Sum(nil)
	return
}

func verifyMAC(messageMAC, secret []byte, timestamp int64) bool {
	message := fmt.Sprintf("%d", timestamp)

	mac := hmac.New(sha256.New, secret)
	//fmt.Print("mac: ", mac)
	mac.Write([]byte(message))
	challenge := mac.Sum(nil)
	// fmt.Print("inside challenge 2: ", challenge)
    return hmac.Equal(messageMAC, challenge)
}

var expires = time.Now().Add(30 * time.Second).Unix()

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("\n--- New Request: %s %s ---\n", r.Method, r.URL.Path)
	//fmt.Print("\n expiry: ", expires)
	//fmt.Print("inside challenge: \n", challenge)
	//println(challenge)
	// jsonData, err := json.Marshal(challenge)
    // if err != nil {
    //     fmt.Println(err)
    //     return
    // }

	// response := Response{
    //     Puzzle: string(jsonData),
    //     Code:    200,
    // }

	if r.Method == http.MethodGet {
		
		challenge := challengePayload(expires)
		fmt.Print("\nChallenge Sent: ", challenge)

		fmt.Printf("Generated Challenge (bytes): %x\n", challenge)
		fmt.Printf("Challenge Expires At: %d\n", expires)

		w.Header().Set("Content Type","application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"challenge": challenge,
			"difficulty": 20,
			"expires_at": expires,
		})
		fmt.Println("GET response sent with challenge")
		return
	} else if r.Method == http.MethodPost {
		defer r.Body.Close()
		var puzzle Puzzle

		w.Header().Set("Content-Type", "application/json")
		err := json.NewDecoder(r.Body).Decode(&puzzle)
		switch {
			case err == io.EOF:
				http.Error(w,"Request Body is empty", http.StatusBadRequest)
				return
			case err != nil:
				http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)  
				return  
		}
		
		fmt.Printf("POST Request Received: Challenge=%s, Solution=%d, Expires=%d\n", puzzle.Challenge, puzzle.Solution, puzzle.Expires)

		c, err := base64.StdEncoding.DecodeString(puzzle.Challenge)
		if err != nil {
			fmt.Print("Error converting to byte: ", err)
			return
		}
		fmt.Printf("\nDecoded Challenge (bytes): %x\n", c)

		if expires > puzzle.Expires {
			//fmt.Print("test")
			http.Error(w,"Time expired, Request again, hehe...", http.StatusBadRequest)
			return 
		}

		isValid := verifyMAC(c, secret, expires)

		fmt.Printf("\n\nMAC valid: %v\n", isValid)
		//fmt.Printf("Recevied Data: ", c)
	} else {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
    	return
	}

}


func main() {

	http.HandleFunc("/", handler)

	http.ListenAndServe(":8000",nil)

	// expires := time.Now().Add(30 * time.Second).Unix()

	// fmt.Print("Main function: ", challengePayload(string(secret),expires))

}