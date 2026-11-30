package email

import (
	"context"
	"net"
	"time"

	mail "github.com/wneessen/go-mail"
)

// DialWithDeadline returns a go-mail dial function whose connection must finish
// the whole SMTP exchange within total. go-mail reads the server greeting
// before it sets any deadline of its own, so without this a server that
// accepts the connection but never answers blocks the sender indefinitely.
func DialWithDeadline(total time.Duration) mail.DialContextFunc {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		var dialer net.Dialer
		conn, err := dialer.DialContext(ctx, network, address)
		if err != nil {
			return nil, err
		}
		if err := conn.SetDeadline(time.Now().Add(total)); err != nil {
			conn.Close()
			return nil, err
		}
		return conn, nil
	}
}
