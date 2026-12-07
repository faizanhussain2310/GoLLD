Functional Requirements
- The vending machine should support multiple products with different prices and quantities.
- The machine should accept coins and notes of different denominations.
- The machine should dispense the selected product and return change if necessary.
- The machine should keep track of the available products and their quantities.
- The machine should handle multiple transactions concurrently and ensure data consistency.
- The machine should provide an interface for restocking products and collecting money.
- The machine should handle exceptional scenarios, such as insufficient funds or out-of-stock products.


Phase 1
Clarifications:
- Regarding different denominations of coins/notes, assuming standard denominations (e.g., ₹1, ₹5, ₹10, ₹20, ₹50, ₹100, ₹200, ₹500)


Phase 2
Entities: 
- Product(ID, name, price)
- InventoryManager()
- Denominations(Enum)
- Bill(ID, List<Product>, AmountReceived, AmountReturned)
- TransactionManager(List<Denominations>, List<Product>, AmountReceived)
- VendingMachine()


Phase 3
Relationships: 
- VendingMachine --has -> Products
- VendingMachine --has -> Bill


Phase 4
Core Data Structures: 
- Using Map for product inventory and transaction tracking


Phase 5
Public API:
- DispenseProduct(List<Product>, AmountReceived)