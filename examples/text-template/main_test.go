package main

func Example() {
	main()
	// Output:
	// Deployment report: checkout v2.4.0
	// ============================================
	//
	//   - eu-west-1  ✅ healthy
	//   - us-east-1  ✅ healthy
	//   - ap-south-1 ❌ failing
	//
	// Notes:
	//   ap-south-1 rolled back automatically.
}
