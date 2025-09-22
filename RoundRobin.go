//Struct to hold a backend server information
type Backend struct {
	URL *url.URL
	Alive bool
	mux sync.RWMutex
	ReverseProxy *httputil.ReverseProxy
}

//Struct to keep track of all backend servers the service is load balancing
type ServerPool struct {
	backends []*Backend // Slice of backend servers
	current uint64
}

u, _ := url.Parse("http://localhost:8000")
rp := httputil.NewSingleHostReverseProxy(u) //Initialises a new reverse proxy

http.HandlerFunc(rp.ServeHTTP)


//Method to set the current index of backend
func (s *ServerPool) NextIndex() int {
	//Atomically increments the current counter by 1
	//Returns the value modded by the total number of backend servers
	//Modding is to 'circle' around to the first server
	return int(atomic.AddUint64(&s.current, uint64(1)) % uint64(len(s.backends)))
}

//Method to get the next alive backend server
func (s *ServerPool) GetNextPeer() *Backend {
	next := s.NextIndex()
	l := len(s.backends) + next
	for i != next; i < l; i++ {
		index := i % len(s.backends)

		if s.backends[index].IsAlive() {
			if i != next {
				atomic.StoreUint64(&s.current, uint64(index))
			}
			return s.backends[index]
		}
	}
	return nil
}

//Method to mark a backend server as alive or dead
func (b *Backend) SetAlive(alive bool) {
	b.mux.Lock()
	b.Alive = alive
	b.mux.Unlock()
}

func (b *Backend) IsAlive() (alive bool) {
	b.mux.RLock()
	alive = b.Alive
	b.mux.RUnlock()
	return
}

//MAIN LOAD BALANCING METHOD
func lb(w http.ResponseWriter, r *http.Request) {
	peer := serverPool.GetNextPeer()
	if peer != nil {
		peer.ReverseProxy.ServeHTTP(w, r)
		return
	}
	http.Error(w, "Service currently not available", http.StatusServiceUnavailable)
}

server := http.Server {
	Addr : fmt.Sprintf(":%d", port),
	Handler : http.HandlerFunc(lb),
}

