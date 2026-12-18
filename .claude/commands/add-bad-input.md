Add a test for this input that logclash must refuse: $ARGUMENTS

1. Add the case to `TestRefusesBadInput` in `tests/integration_test.go`, as files written to a temporary directory.
2. Run `make test`. The input must exit 2 with nothing on standard output, with and without `-fail` and `-json`. If it doesn't, fix the tool.
