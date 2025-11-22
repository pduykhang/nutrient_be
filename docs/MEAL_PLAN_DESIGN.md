# Meal Plan Creation API Design

## Overview

This document outlines the design for creating meal plans. Meal templates are optional and serve as a convenience for the frontend, but users can also add food items directly with serving sizes.

## Request Structure

### CreateMealPlanRequest

```go
type CreateMealPlanRequest struct {
    // Basic plan information
    Name          string    `json:"name" validate:"required"`
    Description   string    `json:"description,omitempty"`
    StartDate     time.Time `json:"startDate" validate:"required"`
    EndDate       time.Time `json:"endDate" validate:"required"`
    PlanType      string    `json:"planType" validate:"required,oneof=weekly monthly"`
    Goal          string    `json:"goal" validate:"required,oneof=weight_loss muscle_gain maintenance"`
    TargetCalories float64  `json:"targetCalories" validate:"required,min=0"`
    
    // Daily meals - array of days with their meals
    DailyMeals    []DailyMealRequest `json:"dailyMeals" validate:"required,min=1"`
}

type DailyMealRequest struct {
    Date          time.Time        `json:"date" validate:"required"`
    Meals         []MealRequest    `json:"meals" validate:"required,min=1"`
    Notes         string           `json:"notes,omitempty"`
}

type MealRequest struct {
    MealType    string                `json:"mealType" validate:"required,oneof=breakfast lunch dinner snack"`
    Time        string                `json:"time,omitempty"` // "07:00" format
    TemplateID  *string               `json:"templateId,omitempty"` // Optional: use template
    FoodItems   []MealFoodItemRequest `json:"foodItems" validate:"required,min=1"` // Direct food items
    Notes       string                `json:"notes,omitempty"`
}

type MealFoodItemRequest struct {
    FoodItemID  string  `json:"foodItemId" validate:"required"`
    ServingUnit string  `json:"servingUnit" validate:"required"`
    Amount      float64 `json:"amount" validate:"required,min=0"`
}
```

## Design Decisions

### 1. Flexible Food Addition

**Option A: Direct Food Items Only**
- Users always specify food items directly
- Simple and straightforward
- No template dependency

**Option B: Template + Override**
- Can use template ID to pre-populate food items
- Can add additional food items or override template items
- More complex but flexible

**Option C: Template OR Direct (Recommended)**
- Either use `templateId` OR provide `foodItems`
- If `templateId` is provided, use template's food items
- If `foodItems` is provided, use those directly
- Cannot use both (validation error)

**Decision: Option C** - Provides flexibility while keeping it simple.

### 2. Date Range Validation

- `StartDate` must be before or equal to `EndDate`
- `EndDate` must be in the future (or today)
- For weekly plans: endDate - startDate should be ~7 days
- For monthly plans: endDate - startDate should be ~30 days
- Daily meals dates must be within [startDate, endDate] range

### 3. Daily Meals Structure

- Each day must have at least one meal
- Date must be unique within the plan
- Dates should be sequential (no gaps required, but recommended)
- DayOfWeek will be calculated automatically from date

### 4. Meal Structure

- Each meal must have at least one food item
- MealType must be valid: breakfast, lunch, dinner, snack
- Time is optional (format: "HH:MM")
- Meal ID will be auto-generated (format: "meal_001", "meal_002", etc.)

### 5. Calculation Flow

1. **For each food item:**
   - Fetch food from database using `foodItemId`
   - Validate `servingUnit` exists in food's serving sizes
   - Calculate nutrients using `calculator.CalculateNutrientsForServing()`

2. **For each meal:**
   - Sum calories and macros from all food items
   - Generate unique meal ID

3. **For each day:**
   - Sum calories and macros from all meals
   - Calculate day of week from date

4. **For the plan:**
   - Sum total calories from all days
   - Calculate target macros based on goal (if not provided)
   - Set status to "draft" initially

### 6. Template Usage

When `templateId` is provided:
- Fetch template from database
- Verify user has access (owns it or it's public)
- Use template's food items
- Still calculate nutrients based on template's amounts
- Can add notes or time

When `foodItems` is provided:
- Use food items directly
- Calculate nutrients for each item

## Request Examples

### Example 1: Simple Plan with Direct Food Items

```json
{
  "name": "Weight Loss Week 1",
  "description": "First week of weight loss journey",
  "startDate": "2025-01-06T00:00:00Z",
  "endDate": "2025-01-12T23:59:59Z",
  "planType": "weekly",
  "goal": "weight_loss",
  "targetCalories": 1800,
  "dailyMeals": [
    {
      "date": "2025-01-06T00:00:00Z",
      "meals": [
        {
          "mealType": "breakfast",
          "time": "07:00",
          "foodItems": [
            {
              "foodItemId": "507f1f77bcf86cd799439011",
              "servingUnit": "gram",
              "amount": 150
            },
            {
              "foodItemId": "507f1f77bcf86cd799439012",
              "servingUnit": "piece",
              "amount": 2
            }
          ],
          "notes": "High protein breakfast"
        },
        {
          "mealType": "lunch",
          "time": "12:30",
          "foodItems": [
            {
              "foodItemId": "507f1f77bcf86cd799439013",
              "servingUnit": "gram",
              "amount": 200
            }
          ]
        }
      ]
    }
  ]
}
```

### Example 2: Plan Using Templates

```json
{
  "name": "Muscle Gain Week 1",
  "startDate": "2025-01-06T00:00:00Z",
  "endDate": "2025-01-12T23:59:59Z",
  "planType": "weekly",
  "goal": "muscle_gain",
  "targetCalories": 2500,
  "dailyMeals": [
    {
      "date": "2025-01-06T00:00:00Z",
      "meals": [
        {
          "mealType": "breakfast",
          "time": "07:00",
          "templateId": "507f1f77bcf86cd799439022",
          "notes": "Using my favorite breakfast template"
        },
        {
          "mealType": "lunch",
          "time": "12:30",
          "foodItems": [
            {
              "foodItemId": "507f1f77bcf86cd799439013",
              "servingUnit": "gram",
              "amount": 250
            }
          ]
        }
      ]
    }
  ]
}
```

### Example 3: Full Week Plan

```json
{
  "name": "Complete Weekly Plan",
  "startDate": "2025-01-06T00:00:00Z",
  "endDate": "2025-01-12T23:59:59Z",
  "planType": "weekly",
  "goal": "maintenance",
  "targetCalories": 2000,
  "dailyMeals": [
    {
      "date": "2025-01-06T00:00:00Z",
      "meals": [
        {
          "mealType": "breakfast",
          "time": "07:00",
          "templateId": "507f1f77bcf86cd799439022"
        },
        {
          "mealType": "lunch",
          "time": "12:30",
          "foodItems": [...]
        },
        {
          "mealType": "dinner",
          "time": "18:00",
          "foodItems": [...]
        }
      ]
    },
    {
      "date": "2025-01-07T00:00:00Z",
      "meals": [...]
    }
    // ... more days
  ]
}
```

## Validation Rules

### Plan Level
1. `name`: Required, max 200 chars
2. `startDate`: Required, must be valid date
3. `endDate`: Required, must be >= startDate
4. `planType`: Required, must be "weekly" or "monthly"
5. `goal`: Required, must be "weight_loss", "muscle_gain", or "maintenance"
6. `targetCalories`: Required, must be > 0, reasonable range (500-5000)
7. `dailyMeals`: Required, at least 1 day

### Daily Meal Level
1. `date`: Required, must be within [startDate, endDate]
2. `date`: Must be unique within the plan
3. `meals`: Required, at least 1 meal per day

### Meal Level
1. `mealType`: Required, must be valid type
2. `time`: Optional, if provided must be "HH:MM" format
3. `templateId`: Optional, if provided must be valid ObjectID
4. `foodItems`: Required if templateId not provided, at least 1 item
5. Cannot have both `templateId` and `foodItems` (validation error)

### Food Item Level
1. `foodItemId`: Required, must be valid ObjectID, must exist in database
2. `servingUnit`: Required, must exist in food's serving sizes
3. `amount`: Required, must be > 0

## Implementation Steps

### 1. Update Request DTOs
- Add `DailyMealRequest`, `MealRequest`, `MealFoodItemRequest` to `internal/dto/request/mealplan.go`
- Update `CreateMealPlanRequest` to include `DailyMeals`

### 2. Create Validator
- Create `internal/pkg/validator/mealplan_validator.go`
- Validate date ranges
- Validate daily meals structure
- Validate meal structure (templateId XOR foodItems)
- Validate food items

### 3. Update Service
- Add `CreateMealPlan` method to `MealPlanService`
- Process daily meals
- Handle template usage
- Calculate nutrients for all food items
- Calculate totals (meal → day → plan)
- Generate meal IDs
- Calculate day of week

### 4. Update Handler
- Implement `Create` method in `MealPlanHandler`
- Use validation helpers
- Use response helpers
- Follow same pattern as meal template handler

### 5. Helper Functions
- `processMealFoodItems`: Calculate nutrients for meal food items
- `processMealFromTemplate`: Process meal using template
- `calculateMealTotals`: Calculate meal totals
- `calculateDayTotals`: Calculate day totals
- `calculatePlanTotals`: Calculate plan totals
- `generateMealID`: Generate unique meal ID
- `getDayOfWeek`: Get day name from date

## Response Structure

The response will follow the existing `MealPlanResponse` structure with:
- All calculated totals
- All food items with calculated nutrients
- Generated meal IDs
- Calculated day of week
- Status set to "draft"

## Error Handling

1. **Invalid date range**: Return validation error
2. **Invalid food item ID**: Return not found error
3. **Invalid serving unit**: Return validation error
4. **Invalid template ID**: Return not found or access denied
5. **Template + FoodItems both provided**: Return validation error
6. **Date outside range**: Return validation error
7. **Duplicate dates**: Return validation error

## Future Enhancements

1. **Bulk template application**: Apply same template to multiple days
2. **Template override**: Use template but allow modifications
3. **Copy previous day**: Copy meals from previous day
4. **Auto-generate from templates**: Generate full week from templates
5. **Nutritional analysis**: Compare actual vs target macros

## Questions to Clarify

1. Should we allow partial plans (not all days filled)?
2. Should we validate that dates are sequential?
3. Should we allow duplicate meal types per day?
4. Should we auto-calculate target macros from goal if not provided?
5. Should we validate that daily totals are close to target calories?


