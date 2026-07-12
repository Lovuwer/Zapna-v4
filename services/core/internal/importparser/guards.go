package importparser

type GuardKey string

const (
	GuardParserEnabled        GuardKey = "import.parser.enabled"
	GuardXLSXEnabled          GuardKey = "import.parser.xlsx.enabled"
	GuardSafeRawValuesEnabled GuardKey = "import.parser.safe_raw_values.enabled"
	GuardEmergencyStop        GuardKey = "import.parser.emergency_stop"
)

type GuardDefinition struct {
	Key     GuardKey
	Default bool
}

func GuardDefinitions() []GuardDefinition {
	return []GuardDefinition{
		{Key: GuardParserEnabled, Default: false},
		{Key: GuardXLSXEnabled, Default: false},
		{Key: GuardSafeRawValuesEnabled, Default: false},
		{Key: GuardEmergencyStop, Default: false},
	}
}

type GuardSnapshot map[GuardKey]bool

func (snapshot GuardSnapshot) stopped() bool { return snapshot[GuardEmergencyStop] }

func (snapshot GuardSnapshot) parserAvailable() bool {
	return snapshot[GuardParserEnabled] && !snapshot.stopped()
}

func (snapshot GuardSnapshot) AllowsParseStart() bool { return snapshot.parserAvailable() }

func (snapshot GuardSnapshot) AllowsWorkerCheckpoint() bool { return snapshot.parserAvailable() }

func (snapshot GuardSnapshot) AllowsXLSX() bool {
	return snapshot.parserAvailable() && snapshot[GuardXLSXEnabled]
}

func (snapshot GuardSnapshot) AllowsSafeRawValues() bool {
	return snapshot.parserAvailable() && snapshot[GuardSafeRawValuesEnabled]
}
