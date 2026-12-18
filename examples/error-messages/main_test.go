package main

func Example() {
	main()
	// Output:
	// cannot load configuration "/etc/app/config.yaml": file does not exist
	//
	// To fix it:
	//   1. create the file:      touch "/etc/app/config.yaml"
	//   2. or point to another:  APP_CONFIG=/path/to/config.yaml
	//   3. or run with defaults: app --no-config
	// not exist: true
	// config error: true /etc/app/config.yaml
}
