package inline

import (
	"bufio"
	"encoding/base64"
	"fmt"
)

// SendKittyPNG sends parameters on the first chunk only.
func SendKittyPNG(out *bufio.Writer, id uint32, png []byte, cols, rows int) {
	if out == nil || len(png) == 0 {
		return
	}
	const chunkSize = 4096
	encoded := base64.StdEncoding.EncodeToString(png)
	for start := 0; start < len(encoded); start += chunkSize {
		end := min(start+chunkSize, len(encoded))
		more := 0
		if end < len(encoded) {
			more = 1
		}
		if start == 0 {
			fmt.Fprintf(out, "\x1b_Ga=T,f=100,i=%d,m=%d,q=2", id, more)
			if cols > 0 {
				fmt.Fprintf(out, ",c=%d", cols)
			}
			if rows > 0 {
				fmt.Fprintf(out, ",r=%d", rows)
			}
			fmt.Fprint(out, ",C=1;")
		} else {
			fmt.Fprintf(out, "\x1b_Gm=%d;", more)
		}
		fmt.Fprintf(out, "%s\x1b\\", encoded[start:end])
	}
}
