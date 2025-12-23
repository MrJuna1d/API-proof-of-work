package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type ChallengeResponse struct {
    Challenge  string `json:"challenge"`
    Difficulty int    `json:"difficulty"`
    ExpiresAt  int64  `json:"expires_at"`
}

type SolutionPayload struct {
    Solution  uint64 `json:"solution"`
    Challenge string `json:"challenge"`
	Expires int64 `json:"expires"`
}

func hasLeadingZeroBits(hash [32]byte, difficulty int) bool {
	count := 0
	
	
    for _, b := range hash {
		for i := 7; i >= 0; i-- {
            if (b>>i)&1 == 0 {
                count++
                if count >= difficulty {
                    return true
                }
            } else {
                return false
            }
        }
    }
    return false
}

func main() {
	url := "http://localhost:8000/"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, _ := http.NewRequestWithContext(ctx, "GET", url,nil)

	client := &http.Client{}

	rsp, err := client.Do(req)

	// fmt.Print("res: ",rsp)

	if err != nil {
		fmt.Print("Client Side Error: ",err)
	}
	defer rsp.Body.Close()

	// var raw map[string]interface{}
	// json.NewDecoder(rsp.Body).Decode(&raw)
	// fmt.Println(raw)

	var data ChallengeResponse
	err = json.NewDecoder(rsp.Body).Decode(&data)
	if err != nil {
		fmt.Print("Response error: ",err)
	}

	c, err := base64.StdEncoding.DecodeString(data.Challenge)
	if err != nil {
		fmt.Print("Error converting to byte: ", err)
		return
	}

	nonce := uint64(0)

	for {
		nonceBytes := make([]byte, 8)
    	binary.BigEndian.PutUint64(nonceBytes, nonce)

		buf := append(c, nonceBytes...)
		hash := sha256.Sum256(buf)


		if hasLeadingZeroBits(hash, data.Difficulty)  {
			//fmt.Print("found solution ", nonce)
			break
		}
		
		nonce++
	}
	
	//fmt.Print("nonce: ",nonce)
	payload := SolutionPayload{
    	Solution:  nonce,
    	Challenge: data.Challenge,
		Expires: data.ExpiresAt,
	}
	jsonBytes, err := json.Marshal(payload)

	//fmt.Print("json in client: ",jsonStr)

	resp, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBytes))
	if err != nil {
		log.Fatalf("Error creating request: %v", err)
    }
	resp.Header.Set("Content-Type", "application/json")
	//fmt.Print("nonce: ",resp.Body)
	
	res, err := client.Do(resp)
	fmt.Print("response from client after sending the data: ", res)
	if err != nil {
    	log.Fatalf("Error sending request: %v", err)
	}
	defer res.Body.Close()
	//fmt.Print(challenge)

}