package telegram

func WhitelistFunc(whitelist []int64) func(userID int64) bool {
	return func(userID int64) bool {
		for _, wl := range whitelist {
			if wl == userID {
				return true
			}
		}

		return false
	}
}
