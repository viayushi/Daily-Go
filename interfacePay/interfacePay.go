package main

import "fmt"

type PaymentGateway interface {
	Charge(amount float64, currency string) (string, error)
}
type StripeProvider struct{ APIKey string }

func (s *StripeProvider) Charge(amount float64, currency string) (string, error) {
	// Logic to call Stripe's SDK
	return "stripe_txn_123", nil
}

// Razorpay implementation
type RazorpayProvider struct{ KeyID, Secret string }

func (r *RazorpayProvider) Charge(amount float64, currency string) (string, error) {
	// Logic to call Razorpay's SDK
	return "rzp_txn_456", nil
}
func ProcessCheckout(gateway PaymentGateway, amount float64) {
	txnID, err := gateway.Charge(amount, "USD")
	if err != nil {
		fmt.Println("Payment Failed")
		return
	}
	fmt.Printf("Payment Successful! Transaction ID: %s\n", txnID)
}
func main() {
	// 1. Initialize our specific providers (The concrete structs)
	stripe := &StripeProvider{APIKey: "sk_test_12345"}
	razorpay := &RazorpayProvider{KeyID: "rzp_live_67890", Secret: "super_secret"}

	// 2. We can now use them interchangeably in our application logic.
	// The 'ProcessCheckout' function doesn't care which one it gets!

	fmt.Println("--- Testing Stripe ---")
	ProcessCheckout(stripe, 50.00)

	fmt.Println("\n--- Testing Razorpay ---")
	ProcessCheckout(razorpay, 75.00)
}

/*
 * ARCHITECTURE NOTE: PAYMENT ABSTRACTION
 * 1. THE PROBLEM: Tightly coupling your checkout logic to a specific
 * SDK (like Stripe) makes it impossible to switch or add providers.
 * 2. THE SOLUTION: Define a 'PaymentGateway' interface. The Checkout
 * function accepts this interface, not the concrete structs.
 * 3. BENEFITS:
 * - Extensibility: Add a new gateway (e.g., PayPal) just by adding
 * a new struct that implements the Charge() method.
 * - Testing: In unit tests, pass a 'MockGateway' instead of a real
 * API client to avoid charging actual money.
 */
/*
 * =========================================================================
 * PRO-STUDY NOTES: INTERFACES & THE STRATEGY PATTERN
 * =========================================================================
 *
 * 1. THE "WHY" (INTERFACE VS STRUCT):
 *    - STRUCTS = The "DATA" (What it is). Static and specific.
 *    - INTERFACES = The "CONTRACT" (What it does). Dynamic and abstract.
 *    - BENEFIT: Interfaces allow "Polymorphism"—writing code that works
 *      with any type, as long as it fulfills the required behavior.
 *
 * 2. THE "CHARGE" METHOD:
 *    - An Interface defines a "Method Signature" (the name, parameters,
 *      and return types).
 *    - 'Charge' is the action. It is the "Plug" that allows different
 *      providers (Stripe, Razorpay) to connect to your app's 'Checkout'.
 *
 * 3. THE GOLDEN RULE OF DECOUPLING:
 *    - Accept Interfaces as parameters in your functions.
 *    - Return Structs from your functions.
 *    - This makes your code "Plug-and-Play"—you can swap payment
 *      providers without rewriting your core checkout logic.
 *
 * 4. PRO-TIP FOR PAYMENTS:
 *    - Never use 'float' for money (rounding errors).
 *    - Always use 'integer' (e.g., 1000 = $10.00) or a dedicated
 *      'decimal' library.
 *
 * =========================================================================
 */
