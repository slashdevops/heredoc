package main

func Example() {
	main()
	// Output:
	//   # nested under the caller's key
	//   replicas: 3
	//   image: nginx:1.27
	//
	// | Function | Allocations |
	// |----------|-------------|
	// | Doc      | 0 or 1      |
	// | Margin   | 0 or 1      |
	//
	// service   port
	// api       8080
}
