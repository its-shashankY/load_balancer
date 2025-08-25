package main

import (
	"net/http/httputil"
	"net/url"
	"fmt"
	"net/http"
	"os"
)

type Server interface{
	Address() string
	IsAlive() bool
	Serve(rw http.ResponseWriter, r *http.Request) 
}

type simpleServer struct{
	Addr string
	proxy *httputil.ReverseProxy
}

func newSimpleServer(Addr string) *simpleServer{
     serveUrl, err:= url.Parse(Addr)
	 handleErr(err)

	 return &simpleServer{
		Addr: Addr,
		proxy: httputil.NewSingleHostReverseProxy(serveUrl),
	 }
}

func handleErr(err error){
	if err!=nil{
		fmt.Printf("err: %v", err)
		os.Exit(1)
	}
}

type LoadBalancer struct{
	Port string
	Server []Server
	RoundRobinCount int
}

func (s *simpleServer) Address() string{
    return s.Addr
}

func (s *simpleServer) IsAlive() bool{
	return true
}

func (s *simpleServer) Serve(rw http.ResponseWriter, r *http.Request){
	s.proxy.ServeHTTP(rw, r)
}

func (lb *LoadBalancer) getNextAvailableServer() Server{
    server:= lb.Server[lb.RoundRobinCount%len(lb.Server)]
	for !server.IsAlive(){
		lb.RoundRobinCount+=1
		server=lb.Server[lb.RoundRobinCount%len(lb.Server)]
	}
	lb.RoundRobinCount+=1
	return server
}

func (lb *LoadBalancer) serverProxy(rw http.ResponseWriter, r *http.Request){
	targetServer:= lb.getNextAvailableServer()
	targetServer.Serve(rw, r)
}

func NewLoadBalancer(port string, servers []Server) *LoadBalancer{
   return &LoadBalancer{
	Port: port,
	RoundRobinCount: 0,
	Server: servers, 
   }
}


func main(){
   servers:= []Server{
	 newSimpleServer("https://www.sankan.com"),
	 newSimpleServer("https://www.bing.com"),
   }
   lb:= NewLoadBalancer("8000", servers)
   handleRedirect:= func(rw http.ResponseWriter,r *http.Request){
	lb.serverProxy(rw, r)
   }
   http.HandleFunc("/", handleRedirect)
   fmt.Println("Server Started at 3000 port")
   if err:= http.ListenAndServe(":3000", nil); err!=nil{
	fmt.Printf("err: %v", err)
   }
}