Clarifications: 

- We will be maintaining two split types, one will be order based split and second would be user level split for the cases where a user paid on behalf of another user.
- We will maintain a transaction history for each user to keep track of payments made and received. This will help in calculating the net balance for each participant in the group order.


Entities: 

- User (ID, Name, Email)
- SplitMethod [Interface] (Type(), CalculateShare())
- Order (ID, TotalAmount, Status, SplitMethod)
- TransactionOrderHistory (ID, UserID, OrderID, Amount, Timestamp, Type [PAID/PENDING])
- TransactionUserHistory (ID, UserID, Amount, Timestamp, Type [PAID/PENDING], RelatedUserID)


Public APIs: 

