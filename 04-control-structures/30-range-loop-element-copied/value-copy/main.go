package main

import (
	"fmt"
	"strings"
)

type account struct {
	balance float32
}

// ⚠️ Mutating the loop variable mutates only the copy, not the original slice element.

func main() {
	// ⚠️ bug
	accounts := createAccounts()
	for _, a := range accounts {
		a.balance += 1000
	}
	fmt.Println(accounts) // [{100} {200} {300}]

	// 👍 the fix: using indexes
	accounts = createAccounts()
	for i := range accounts {
		accounts[i].balance += 1000
	}
	fmt.Println(accounts) // [{1100} {1200} {1300}]

	// 👍 the fix: using pointers
	accountsPtr := createAccountsPtr()
	for _, a := range accountsPtr {
		a.balance += 1000
	}
	printAccountsPtr(accountsPtr) // [{1100} {1200} {1300}]
}

// values
func createAccounts() []account {
	return []account{
		{balance: 100.},
		{balance: 200.},
		{balance: 300.},
	}
}

// pointers (just the same init code as for values)
func createAccountsPtr() []*account {
	return []*account{
		{balance: 100.},
		{balance: 200.},
		{balance: 300.},
	}
}

func printAccountsPtr(accounts []*account) {
	sb := strings.Builder{}
	sb.WriteString("[")
	s := make([]string, len(accounts))
	for i, account := range accounts {
		s[i] = fmt.Sprintf("{%.0f}", account.balance)
	}
	sb.WriteString(strings.Join(s, " "))
	sb.WriteString("]")
	fmt.Println(sb.String())
}
