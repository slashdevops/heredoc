package main

func Example() {
	main()
	// Output:
	// -- active users
	// SELECT id, name, email
	//   FROM users
	//  WHERE active = true
	//    AND created_at > $1
	//  ORDER BY name
	//
	// -- insert user
	// INSERT INTO users (name, email)
	// VALUES ($1, $2)
	// RETURNING id
	//
	// -- sign-ups
	//   WITH recent AS (
	//     SELECT * FROM users WHERE created_at > now() - interval '7 days'
	//   )
	// SELECT date_trunc('day', created_at) AS day, count(*)
	//   FROM recent
	//  GROUP BY day
}
