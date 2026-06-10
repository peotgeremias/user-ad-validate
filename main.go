package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/go-ldap/ldap/v3"
)

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Result struct {
	Username string
	Status   string
	Error    string
}

func main() {
	ldapServer := flag.String(
		"ldap",
		"",
		"Servidor LDAP (ex: ldaps://dc01.empresa.local:636)",
	)

	domain := flag.String(
		"domain",
		"",
		"Domínio AD (ex: empresa.local)",
	)

	usersFile := flag.String(
		"file",
		"users.json",
		"Arquivo JSON contendo usuários",
	)

	flag.Parse()

	if *ldapServer == "" || *domain == "" {
		flag.Usage()
		os.Exit(1)
	}

	users, err := loadUsers(*usersFile)
	if err != nil {
		fmt.Printf("Erro ao ler arquivo: %v\n", err)
		os.Exit(1)
	}

	results := validateUsers(*ldapServer, *domain, users)

	printResults(results)

	hasFailure := false

	for _, r := range results {
		if r.Status == "FAILED" {
			hasFailure = true
			break
		}
	}

	if hasFailure {
		os.Exit(1)
	}
}

func loadUsers(filename string) ([]User, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var users []User

	err = json.Unmarshal(data, &users)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func validateUsers(
	ldapServer string,
	domain string,
	users []User,
) []Result {

	var wg sync.WaitGroup

	resultsChan := make(chan Result, len(users))

	for _, user := range users {
		wg.Add(1)

		go func(u User) {
			defer wg.Done()

			resultsChan <- validateUser(
				ldapServer,
				domain,
				u,
			)

		}(user)
	}

	wg.Wait()
	close(resultsChan)

	var results []Result

	for result := range resultsChan {
		results = append(results, result)
	}

	return results
}

func validateUser(
	ldapServer string,
	domain string,
	user User,
) Result {

	conn, err := ldap.DialURL(ldapServer)

	if err != nil {
		return Result{
			Username: user.Username,
			Status:   "FAILED",
			Error:    err.Error(),
		}
	}

	defer conn.Close()

	conn.SetTimeout(5 * time.Second)

	bindUser := fmt.Sprintf(
		"%s@%s",
		user.Username,
		domain,
	)

	err = conn.Bind(
		bindUser,
		user.Password,
	)

	if err != nil {
		return Result{
			Username: user.Username,
			Status:   "FAILED",
			Error:    err.Error(),
		}
	}

	return Result{
		Username: user.Username,
		Status:   "OK",
	}
}

func printResults(results []Result) {

	fmt.Println()
	fmt.Println("==========================================================")
	fmt.Println("AD VALIDATOR")
	fmt.Println("==========================================================")
	fmt.Println()

	fmt.Printf(
		"%-30s %-10s %s\n",
		"USUARIO",
		"STATUS",
		"ERRO",
	)

	fmt.Println("---------------------------------------------------------------------")

	for _, r := range results {

		status := "✅ OK"

		if r.Status == "FAILED" {
			status = "❌ FAIL"
		}

		fmt.Printf(
			"%-30s %-10s %s\n",
			r.Username,
			status,
			r.Error,
		)
	}

	fmt.Println()
}
