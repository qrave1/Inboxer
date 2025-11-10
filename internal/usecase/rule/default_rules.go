package rule

func DefaultRules() []Rule {
	return []Rule{
		{
			Match: Match{
				Contains: []string{"врач", "клиника", "доктор", "приём"},
			},
			Action: Action{
				Category: "health",
				RemindIn: "24h",
			},
		},
		{
			Match: Match{
				Contains: []string{"созвон", "встреча", "мит", "звонок"},
			},
			Action: Action{
				Category: "meeting",
				RemindIn: "2h",
			},
		},
		{
			Match: Match{
				Contains: []string{"покупка", "купить", "магазин"},
			},
			Action: Action{
				Category: "shopping",
				RemindIn: "6h",
			},
		},
		{
			Match: Match{
				Contains: []string{"важно", "срочно"},
			},
			Action: Action{
				Category: "important",
				RemindIn: "1h",
			},
		},
		{
			Match: Match{
				Contains: []string{"работа", "таска", "задача"},
			},
			Action: Action{
				Category: "work",
				RemindIn: "1h",
			},
		},
		{
			Match: Match{
				Contains: []string{"код", "баг", "фикс", "программирование"},
			},
			Action: Action{
				Category: "programming",
			},
		},
		{
			Match: Match{
				Contains: []string{"пет"},
			},
			Action: Action{
				Category: "pet-projects",
			},
		},
	}
}
