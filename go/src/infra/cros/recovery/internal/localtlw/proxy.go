package localtlw

import (
	"fmt"
	"io"
	"net"
	"sync"

	// "golang.org/x/crypto/ssh"
	// "infra/cros/recovery/tlw"
	"go.chromium.org/luci/common/errors"
	"infra/libs/sshpool"
)

type ProxyPool struct {
	proxies map[string]*proxy
}

func NewProxyPool() *ProxyPool {
	return &ProxyPool{
		proxies: make(map[string]*proxy),
	}
}
func (p *ProxyPool) Close() (err error) {
	for _, p := range p.proxies {
		err = p.Close()
		if err != nil {
			return
		}
	}
	return
}
func createProxyKey(host string, remotePort int) string {
	return fmt.Sprintf("%s|%d", host, remotePort)
}
func (p *ProxyPool) GetProxy(pool *sshpool.Pool, host string, remotePort int, errFuncs ...func(error)) (*proxy, error) {
	k := createProxyKey(host, remotePort)
	if proxy, ok := p.proxies[k]; ok {
		proxy.errFuncs = errFuncs
		return proxy, nil
	}
	proxy, err := newProxy(pool, host, remotePort, errFuncs...)
	if err != nil {
		return nil, err
	}
	p.proxies[k] = proxy
	return proxy, nil
}

type proxy struct {
	host     string
	connFunc func() (net.Conn, error)
	ls       net.Listener
	mutex    sync.Mutex
	errFuncs []func(error)
}

const (
	localAddr          = "127.0.0.1:0"
	remoteAddrTemplate = "127.0.0.1:%d"
)

func newProxy(pool *sshpool.Pool, host string, remotePort int, errFuncs ...func(error)) (*proxy, error) {
	remoteAddr := fmt.Sprintf(remoteAddrTemplate, remotePort)
	connFunc := func() (net.Conn, error) {
		conn, err := pool.Get(host)
		if err != nil {
			return nil, errors.Annotate(err, "get proxy %q: fail to get client from pool", host).Err()
		}
		defer pool.Put(host, conn)
		// Establish connection with remote server
		return conn.Dial("tcp", remoteAddr)
	}
	// Create listener for local port
	local, err := net.Listen("tcp", localAddr)
	if err != nil {
		return nil, err
	}
	proxy := &proxy{
		host:     host,
		ls:       local,
		connFunc: connFunc,
		errFuncs: errFuncs,
	}
	// Start a goroutine that services the listener and launches
	// a new goroutine to handle each incoming connection.
	go func() {
		for {
			local, err := proxy.ls.Accept()
			if err != nil {
				break
			}
			go func() {
				if err := proxy.handleConn(local); err != nil && len(proxy.errFuncs) > 0 {
					proxy.mutex.Lock()
					for _, ef := range proxy.errFuncs {
						ef(err)
					}
					proxy.mutex.Unlock()
				}
			}()
		}
	}()
	return proxy, nil
}

// Close stops listening for incoming connections.
func (p *proxy) Close() error {
	p.mutex.Lock()
	p.errFuncs = nil
	p.mutex.Unlock()
	return p.ls.Close()
}

// handleConn establishes a new connection to the destination port using connFunc
// and copies data between it and src. It closes src before returning.
func (p *proxy) handleConn(src net.Conn) error {
	defer src.Close()

	dst, err := p.connFunc()
	if err != nil {
		return err
	}
	defer dst.Close()

	ch := make(chan error)
	go func() {
		_, err := io.Copy(src, dst)
		ch <- err
	}()
	go func() {
		_, err := io.Copy(dst, src)
		ch <- err
	}()

	var firstErr error
	for i := 0; i < 2; i++ {
		if err := <-ch; err != io.EOF && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
func (p *proxy) Host() string {
	return p.host
}

func (p *proxy) LocalAddr() string {
	return p.ls.Addr().String()
}
