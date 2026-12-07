package main

type SplitWise interface {
	CreateUser(name, email string) int32
	CreateGroup(createdBy int32, name string, currency currency) int32
	AddUserToGroup(userId, groupId int32) error
	AddExpense(description string, groupId int32, paidBy int32, strategy strategyPatternForCalculation) error
	GetGroupExpenses(groupId int32) (map[int32]map[int32]float32, error)
	ClearSplit(paidBy, paidTo, groupId int32) error
}

var _ SplitWise = (*SplitWiseImpl)(nil)

type SplitWiseImpl struct {
	expenseManager *ExpenseManager
	userManager    *UserManager
	groupManager   *GroupManager
}

var globalUserManager *UserManager

func CreateSplitWise() *SplitWiseImpl {
	globalUserManager = NewUserManager()
	return &SplitWiseImpl{
		expenseManager: NewExpenseManager(),
		userManager:    globalUserManager,
		groupManager:   NewGroupManager(),
	}
}

func (s *SplitWiseImpl) CreateUser(name, email string) int32 {
	return s.userManager.AddUser(name, email)
}

func (s *SplitWiseImpl) CreateGroup(createdBy int32, name string, currency currency) int32 {
	return s.groupManager.AddGroup(createdBy, name, currency)
}

func (s *SplitWiseImpl) AddUserToGroup(userId, groupId int32) error {
	isUserPresent := s.userManager.IsUserPresent(userId)
	if !isUserPresent {
		return ErrUserNotFound
	}
	isGroupPresent := s.groupManager.IsGroupPresent(groupId)
	if !isGroupPresent {
		return ErrGroupNotFound
	}
	s.groupManager.AddMember(groupId, userId)
	return nil
}

func (s *SplitWiseImpl) AddExpense(description string, groupId int32, paidBy int32, strategy strategyPatternForCalculation) error {
	membersOfGroup, err := s.groupManager.GetGroupMembers(groupId)
	if err != nil {
		return err
	}
	split := strategy.GetSplitAmount(paidBy, membersOfGroup)
	if split == nil {
		return ErrInvalidSplit
	}
	if err := s.groupManager.ApplySplit(groupId, paidBy, split); err != nil {
		return err
	}
	return s.expenseManager.AddExpenseChecked(description, groupId, strategy)
}

func (s *SplitWiseImpl) GetGroupExpenses(groupId int32) (map[int32]map[int32]float32, error) {
	expenses, err := s.groupManager.GetGroupSplit(groupId)
	if err != nil {
		return nil, err
	}
	return expenses, nil
}

func (s *SplitWiseImpl) ClearSplit(paidBy, paidTo, groupId int32) error {
	return s.groupManager.ClearSplit(groupId, paidBy, paidTo)
}