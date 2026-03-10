package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type Info struct {
	Name         string `json:"full_name"`
	Description  string `json:"description"`
	ForksCount   int    `json:"forks_count"`
	StarsCount   int    `json:"stargazers_count"`
	CreationDate string `json:"created_at"`
}

func printInfo(parsedData Info) {
	fmt.Println("Full name:", parsedData.Name)
	fmt.Println("Description:", parsedData.Description)
	fmt.Println("Number of forks:", parsedData.ForksCount)
	fmt.Println("Number of stars:", parsedData.StarsCount)

	tUTC, err := time.Parse(time.RFC3339, parsedData.CreationDate)
	if err != nil {
		log.Fatalf("error parsing time: %s\n", err)
		return
	}

	fmt.Println("Creation date (Y-M-D H:M:S):", tUTC)
}

func getInputInfo() (string, string) {
	var owner, repo string

	fmt.Print("Write the name of the repository owner (hit ENTER to continue): ")
	_, err := fmt.Scanln(&owner)
	if err != nil {
		log.Fatalf("input error: %s\n", err)
	}

	fmt.Print("Write the name of the repository (hit ENTER to continue): ")
	_, err = fmt.Scanln(&repo)
	if err != nil {
		log.Fatalf("input error: %s\n", err)
	}
	fmt.Print("\n")

	return owner, repo
}

func getResponseInfo(owner, repo string) Info {
	requestUrl := fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo)

	req, err := http.Get(requestUrl)
	if err != nil {
		log.Fatalf("error while making http request: %s\n", err)
	}

	defer req.Body.Close()

	if req.StatusCode != http.StatusOK {
		log.Fatalf("bad code status: %d", req.StatusCode)
	}

	var parsedData Info

	err = json.NewDecoder(req.Body).Decode(&parsedData)
	if err != nil {
		log.Fatalf("error while parsing json response: %s\n", err)
	}

	return parsedData
}

func main() {
	owner, repo := getInputInfo()

	parsedData := getResponseInfo(owner, repo)

	printInfo(parsedData)
}
