package inline

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
)

func TestKittyChunks(t *testing.T) {
	for _, size := range []int{3072, 3075} {
		var b bytes.Buffer
		w := bufio.NewWriter(&b)
		SendKittyPNG(w, 17, make([]byte, size), 12, 6)
		if err := w.Flush(); err != nil {
			t.Fatal(err)
		}

		// 3072 zero bytes fill one 4096-character base64 chunk exactly.
		chunk := strings.Repeat("A", 4096)
		want := "\x1b_Ga=T,f=100,i=17,m=0,q=2,c=12,r=6,C=1;" + chunk + "\x1b\\"
		if size > 3072 {
			want = "\x1b_Ga=T,f=100,i=17,m=1,q=2,c=12,r=6,C=1;" + chunk + "\x1b\\\x1b_Gm=0;AAAA\x1b\\"
		}
		if b.String() != want {
			t.Errorf("bad framing for %d bytes", size)
		}
	}
}
