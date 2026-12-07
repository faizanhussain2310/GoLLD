package main

import (
	"fmt"
	"sort"
	"strings"
)

func main() {
	splitwise := CreateSplitWise()

	faizan := splitwise.CreateUser("Faizan", "faizanhussain@gmail.com")
	naman := splitwise.CreateUser("Naman", "naman@gmail.com")
	aryan := splitwise.CreateUser("Aryan", "aryan@gmail.com")
	manish := splitwise.CreateUser("Manish", "manish@gmail.com")

	group1 := splitwise.CreateGroup(faizan, "Friends", INR)
	for _, uid := range []int32{naman, aryan, manish} {
		if err := splitwise.AddUserToGroup(uid, group1); err != nil {
			fmt.Println("Error:", err)
		}
	}

	strategy1 := NewEqualSplit(400)
	if err := splitwise.AddExpense("Party", group1, faizan, strategy1); err != nil {
		fmt.Println("Error:", err)
	}
	printBalances("After 'Party' (equal split of INR 400, paid by Faizan)", splitwise, group1)

	exactSplit := map[int32]float32{
		faizan: 120,
		naman:  50,
		aryan:  30,
		manish: 100,
	}
	strategy2 := NewExactSplit(300, exactSplit)
	if err := splitwise.AddExpense("Celebration", group1, faizan, strategy2); err != nil {
		fmt.Println("Error:", err)
	}
	printBalances("After 'Celebration' (exact split of INR 300, paid by Faizan)", splitwise, group1)
}

func printBalances(title string, splitwise *SplitWiseImpl, groupId int32) {
	balances, err := splitwise.GetGroupExpenses(groupId)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println()
	fmt.Println(title)
	fmt.Println(strings.Repeat("=", 60))

	debts := flattenDebts(balances)
	if len(debts) == 0 {
		fmt.Println("  All settled up!")
	}
	for _, d := range debts {
		fmt.Printf("  %-8s --> %-8s  INR %8.2f\n", d.from, d.to, d.amount)
	}
	fmt.Println()
}

type debt struct {
	from   string
	to     string
	amount float32
}

func flattenDebts(balances map[int32]map[int32]float32) []debt {
	var debts []debt
	for debtor, creditors := range balances {
		for creditor, amount := range creditors {
			if amount > 0 && debtor != creditor {
				debts = append(debts, debt{from: userName(debtor), to: userName(creditor), amount: amount})
			}
		}
	}
	sort.Slice(debts, func(i, j int) bool {
		if debts[i].from != debts[j].from {
			return debts[i].from < debts[j].from
		}
		return debts[i].amount > debts[j].amount
	})
	return debts
}

func userName(id int32) string {
	if u, ok := globalUserManager.LookupUser(id); ok {
		return u.Name()
	}
	return fmt.Sprintf("User#%d", id)
}
