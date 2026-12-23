package main

var present, space = true, true

func mounted() bool           { return present }
func room(string, int64) bool { return space }
func main()                   { panic("Linux ARM64 only") }
