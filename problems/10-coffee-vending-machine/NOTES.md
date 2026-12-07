Functional Requirements
- The coffee vending machine should support different types of coffee, such as espresso, cappuccino, and latte.
- Each type of coffee should have a specific price and recipe (ingredients and their quantities).
- The machine should have a menu to display the available coffee options and their prices.
- Users should be able to select a coffee type and make a payment.
- The machine should dispense the selected coffee and provide change if necessary.
- The machine should track the inventory of ingredients and notify when they are running low.
- The machine should handle multiple user requests concurrently and ensure thread safety.


Phase 1
Clarifications: 
- Regarding quantity of Ingredients, i am assuming for milk and water it will be in milliliters and for coffee, syrups and form it will be in grams.
- For denominations, the machine should support standard coin denominations (e.g., ₹1, ₹2, ₹5, ₹10).
- For the scenerio of notifying when ingredients are running low, ideally there will be some background process that continuously monitors the inventory and sends notifications when necessary. but for this LLD problem, we will be notifying only when some customer requests a coffee and the machine runs out of ingredients/less than threshold.


Phase 2
Entities
- CoffeeItem (Interface) -> (name: CoffeeType, price: int64, recipe: map[string]int64)
- CoffeeType (Enum) -> (espresso, cappuccino, latte)
- CoffeeItemManager (Struct) -> (items: map[CoffeeType]CoffeeItem)
- Ingredient (Struct) -> (name: string)
- Inventory (Struct) -> (ingredient: map[int64]int64)
- Denominations (Enum) -> (₹1, ₹2, ₹5, ₹10, ₹20, ₹50, ₹100, ₹200, ₹500)
- DenominationManager (Struct) -> (denominations: map[Denominations]int64)
- CoffeeMachine (Struct) -> (inventory: Inventory, itemManager: CoffeeItemManager, denominationManager: DenominationManager)


Phase 3
Relationships: 
- CoffeeItem --has a -> CoffeeType
- DenominationManager --has a -> Denominations
- CoffeeMachine --has a -> CoffeeItem
- CoffeeMachine --has a -> DenominationManager


Phase 4
Core Data Structures: 
- Using map for storing inventory and denominations
- Using mutex for thread safety


Phase 5
Public API:
- AddCoffeeItem(coffeeItem CoffeeItem)
- AddIngredient(ingredient Ingredients)
- IncreaseIngredientQuantity(ingredientId string, quantity int64)
- DecreaseIngredientQuantity(ingredientId string, quantity int64)
- DispenseCoffee(coffeeType CoffeeType, amount int64)