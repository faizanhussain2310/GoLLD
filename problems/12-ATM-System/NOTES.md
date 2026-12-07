Functional Requirements
- The ATM system should support basic operations such as balance inquiry, cash withdrawal, and cash deposit.
- Users should be able to authenticate themselves using a card and a PIN (Personal Identification Number).
- The system should interact with a bank's backend system to validate user accounts and perform transactions.
- The ATM should have a cash dispenser to dispense cash to users.
- The system should handle concurrent access and ensure data consistency.
- The ATM should have a user-friendly interface for users to interact with.


Phase 1
Clarifications: 
- Assuming the start flow would be user has to first request an ATM card and create a 4-digit PIN before they can use the system.
- For cash withdrawal, assuming ATM would have pre-defined cash denominations (e.g., ₹100, ₹200, ₹500) and dispense cash in multiples of those denominations.


Phase 2
Entities: 
- BankAccount(name, DOB, AccountNumber, Balance)
- DebitCard(CardNumber, Pin, CVV, AccountNumber)
- BankAccountManager(map[AccountNumber]BankAccount)
- DebitCardManager(map[CardNumber]DebitCard)
- CashDispenser(map[Denomination]int64)
- Denomination(Enum)
- ATMSystem(BankAccountManager, DebitCardManager, CashDispenser)


Phase 3
Relationships:
- BankAccountManager manages BankAccounts
- DebitCardManager manages DebitCards
- ATMSystem uses CashDispenser, BankAccountManager, and DebitCardManager


Phase 4
Core Data Structures:
- Using maps for efficient lookups


Phase 5
Public API: 
- CreateAccount(name, DOB) (BankAccount)
- IssueDebitCard(accountNumber) (DebitCard, error)
- CreatePin(cardNumber, pin) error
- AddChangeToATM(map[Denomination]int64)
- GetAccountBalance(cardNumber) (int64, error)
- SendMoney(senderAccountNumber, receiverAccountNumber, pin, amount) error
- AddMoneyToAccount(accountNumber, amount) error
- WithdrawMoneyFromAccount(cardNumber, pin, amount) (map[ChangeDenomination]int64, error)