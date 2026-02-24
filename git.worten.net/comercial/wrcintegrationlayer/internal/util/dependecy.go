package util

func BuildDependecyName(reader, dependecy string) string {
	return reader + "|" + dependecy
}

func BuildDependecyOutboundUpserterName(reader, dependecy string) string {
	return reader + "-" + dependecy
}
