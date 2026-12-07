package main

import (
	"sync"
	"testing"
)

func setupRaceTestGroup(t *testing.T) (int32, *SplitWiseImpl, []int32) {
	t.Helper()
	splitwise := CreateSplitWise()

	payer := splitwise.CreateUser("Payer", "payer@x.com")
	memberIds := []int32{payer}
	for _, name := range []string{"A", "B", "C", "D"} {
		memberIds = append(memberIds, splitwise.CreateUser(name, name+"@x.com"))
	}

	groupId := splitwise.CreateGroup(payer, "RaceGroup", INR)
	for _, uid := range memberIds[1:] {
		if err := splitwise.AddUserToGroup(uid, groupId); err != nil {
			t.Fatalf("AddUserToGroup: %v", err)
		}
	}
	return groupId, splitwise, memberIds
}

func TestConcurrentExpensesSumToTotal(t *testing.T) {
	groupId, splitwise, members := setupRaceTestGroup(t)
	payer := members[0]

	const goroutines = 10
	const amountPerExpense = float32(100)

	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- splitwise.AddExpense("concurrent", groupId, payer, NewEqualSplit(amountPerExpense))
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("AddExpense: %v", err)
		}
	}

	balances, err := splitwise.GetGroupExpenses(groupId)
	if err != nil {
		t.Fatalf("GetGroupExpenses: %v", err)
	}
	for _, member := range members[1:] {
		got := balances[member][payer]
		want := float32(goroutines) * (amountPerExpense / float32(len(members)))
		if got != want {
			t.Errorf("member %d: got %.2f, want %.2f", member, got, want)
		}
	}
}

func TestConcurrentReadWhileWriting(t *testing.T) {
	groupId, splitwise, members := setupRaceTestGroup(t)
	payer := members[0]

	var wg sync.WaitGroup
	stop := make(chan struct{})

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				if _, err := splitwise.GetGroupExpenses(groupId); err != nil {
					t.Errorf("GetGroupExpenses: %v", err)
					return
				}
			}
		}
	}()

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := splitwise.AddExpense("concurrent", groupId, payer, NewEqualSplit(50)); err != nil {
				t.Errorf("AddExpense: %v", err)
			}
		}()
	}
	close(stop)
	wg.Wait()
}

func TestExpenseNotRecordedWhenSplitRejected(t *testing.T) {
	groupId, splitwise, members := setupRaceTestGroup(t)
	payer := members[0]

	nonMember := splitwise.CreateUser("Outsider", "out@x.com")
	exact := map[int32]float32{
		payer:     50,
		nonMember: 50, // non-member in split -> ApplySplit must reject
	}
	err := splitwise.AddExpense("bad", groupId, payer, NewExactSplit(100, exact))
	if err == nil {
		t.Fatal("expected error for non-member in split")
	}
	if !isExpenseCountZero(splitwise) {
		t.Error("expense recorded despite rejected split")
	}
}

func isExpenseCountZero(s *SplitWiseImpl) bool {
	s.expenseManager.mu.RLock()
	defer s.expenseManager.mu.RUnlock()
	return len(s.expenseManager.expenses) == 0
}
