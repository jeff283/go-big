package tools

import "time"

type mockDb struct{}

func (db *mockDb) SetupDatabase() error {
	return nil
}

func (db *mockDb) GetUserCoins(username string) *CoinDetails {

	DbCallSim()

	var clientData = CoinDetails{}
	clientData, ok := mockCoinDetails[username]
	if !ok {
		return nil
	}
	return &clientData

}

func (db *mockDb) GetUserLoginDetails(username string) *LoginDetails {
	DbCallSim()

	var userData = LoginDetails{}
	userData, ok := mockLoginDetails[username]
	if !ok {
		return nil
	}
	return &userData

}

func DbCallSim() {
	// Db call sim
	time.Sleep(time.Second * 1)

}

var mockLoginDetails = map[string]LoginDetails{
	"jdoe": {
		AuthToken: "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
		Username:  "jdoe",
	},
	"asmith": {
		AuthToken: "b2c3d4e5-f6a7-8901-bcde-f21345678901",
		Username:  "asmith",
	},
	"mwilliams": {
		AuthToken: "c3d4e5f6-a7b8-9012-cdef-321456789012",
		Username:  "mwilliams",
	},
	"kbrown": {
		AuthToken: "d4e5f6a7-b8c9-0123-def0-432156789012",
		Username:  "kbrown",
	},
	"rjohnson": {
		AuthToken: "e5f6a7b8-c9d0-1234-ef01-543267890123",
		Username:  "rjohnson",
	},
}

var mockCoinDetails = map[string]CoinDetails{
	"jdoe": {
		Coins:    1500,
		Username: "jdoe",
	},
	"asmith": {
		Coins:    8200,
		Username: "asmith",
	},
	"mwilliams": {
		Coins:    320,
		Username: "mwilliams",
	},
	"kbrown": {
		Coins:    15750,
		Username: "kbrown",
	},
	"rjohnson": {
		Coins:    990,
		Username: "rjohnson",
	},
}
