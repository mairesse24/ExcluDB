package main

import (
	"testing"
	"time"
)

func TestPhaseBProcess(t *testing.T) {
	binary := buildCLI(t)
	dir := t.TempDir()
	run := func(input, want string) {
		t.Helper()
		stdout, stderr, err := runProcess(t, binary, dir, input)
		if err != nil || stdout != want || stderr != "" {
			t.Fatalf("exit = %v, stdout = %q, stderr = %q, want stdout %q", err, stdout, stderr, want)
		}
	}
	run("HSET h z Z\nHSET h a first\nHSET h a second\nHGET h missing\n"+
		"LPUSH l middle\nRPUSH l last\nLPUSH l first\nSET legacy keep\n",
		"1\n1\n0\n\n1\n2\n3\nOK\n")
	killAfterReply(t, binary, dir, "HSET h m saved\n", "1\n")
	run("HGETALL h\nLRANGE l -2 -1\nLRANGE l -99 99\nLRANGE l 9 10\nLPOP l\n"+
		"GET h\nMGET legacy l\nINCR h\nHSET l a b\nLPOP h\nLRANGE l x 1\nRANGE \"\" \"\"\n",
		"a\nsecond\nm\nsaved\nz\nZ\nmiddle\nlast\nfirst\nmiddle\nlast\n\nfirst\n"+
			"ERR wrong type\nERR wrong type\nERR wrong type\nERR wrong type\nERR wrong type\nERR invalid integer argument\n"+
			"h\nl\nlegacy\nEND\n")
	run("LPOP l\nLPOP l\nLPOP l\nEXISTS l\nMSET h replaced n \"\"\nGET h\nHGET h a\nDEL h\n",
		"middle\nlast\n\n0\nOK\nreplaced\nERR wrong type\n1\n")
	run("HSET timed field value\nTTL timed\nEXPIRE missing 1\nEXPIRE timed 9223372036854775807\n",
		"1\n-1\n0\nERR integer overflow\n")
	killAfterReply(t, binary, dir, "EXPIRE timed 1\n", "1\n")
	time.Sleep(time.Second)
	run("HGET timed field\nTTL timed\nEXISTS timed\nDEL timed\nRANGE \"\" \"\"\n"+
		"RPUSH timed item\nTTL timed\nEXPIRE timed 0\nTTL timed\nFLUSHDB\n",
		"\n-2\n0\n0\nlegacy\nn\nEND\n1\n-1\n1\n-2\nOK\n")
	run("RANGE \"\" \"\"\nTTL legacy\n", "END\n-2\n")
}
