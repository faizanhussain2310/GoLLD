Clarifications: 

- Assuming there is a rule engine for validating the coupons, like some coupons may not be combinable with others, or some may only apply to certain categories of food. How would you handle such rules in your design?To handle complex rules for coupon validation in the design of the coupon/discount engine, we can implement a rule engine that allows for flexible and extensible rule definitions. Here’s how we can approach it:
- We will be maintaining the count of the coupon usage as well 
- Assming users can apply multiple coupons to their cart, we will need to handle the logic for combining coupons and ensuring that the rules for combinability are respected.
- Assuming DiscountCoupons can be used only once per user, we will need to track the usage of each coupon by user ID to enforce this rule.


Entities: 

- Discount [Interface] (MinimumOrderValue, MaxDiscountCap, ExpiryDate, UsageLimit, IsActive)
- DiscountCoupon (ID, Code, Discount, map[UserID]struct{}, CreatedBy (RestaurantID), CreatedAt)


Public APIs: 

- CreateCoupon(Code, Discount, CreatedBy, CreatedAt) error
- ChangeStatus(CouponID, IsActive) error
- ApplyCoupon(UserID, CouponCode, CartValue) (DiscountAmount, error)


Discount Interface: 

```go
type Discount Interface {
	GetMinimumOrderValue() int64 // money always in cents
  GetMaxDiscountCap() int64
  GetExpiryDate() time.Time
  GetUsageLimit() int
  IsActive() bool
  ApplyDiscount(cartValue int64) (discountAmount int64, err error)
}

type FixedDiscount struct {
  MinimumOrderValue int64
  MaxDiscountCap    int64
  ExpiryDate        time.Time
  UsageLimit        int
  Active            bool
}

type PercentDiscount struct {
  MinimumOrderValue int64
  MaxDiscountCap    int64
  ExpiryDate        time.Time
  UsageLimit        int
  Active            bool
}

type DiscountCoupon struct {
  ID        string
  Code      string
  Discount  Discount
  Usage     map[string]struct{} // map of UserID to struct{} to track usage
  CreatedBy string               // RestaurantID
  CreatedAt time.Time
}

```

Core Functionalities: 

```go
func (sys *CouponSystem) ApplyDiscount(UserID string, CouponCode string, CartValue int64) (int64, error) {
	// Implementation here
	for _, discount := range Discounts {
    if discount.IsActive() {
      cartValue -= discount.ApplyDiscount(cartValue)
      cartValue = max(cartValue, 0) // Ensure cart value doesn't go negative	
    }
  }

  return cartValue, nil
}
```

DB Schema: 

```sql
Discount (id, discount_type, minimum_order_value, max_discount_cap, expiry_date, usage_limit, is_active)
DicountCoupon (id, code, discount_id, created_by, created_at)
DiscountUsage (id, coupon_id, user_id)

```