package gopherrouter

import (
	"net/http"
	"strings"
	"sync"
)

type Engine struct {
	*RouterGroup
	root *node
	pool sync.Pool
}

type RouterGroup struct {
	prefix      string
	middlewares []HandlerFunc
	engine      *Engine
}

func New() *Engine {
	engine := &Engine{root: &node{}}
	engine.RouterGroup = &RouterGroup{engine: engine}
	engine.pool.New = func() interface{} {
		return &Context{}
	}
	engine.Use(Logger(), Recovery())
	return engine
}

func (e *Engine) Run(addr string) error {
	if addr == "" {
		addr = ":8080"
	}
	return http.ListenAndServe(addr, e)
}

func (e *Engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	parts := parsePath(r.URL.Path)

	c := e.pool.Get().(*Context)

	c.Writer = w
	c.Request = r
	c.index = -1
	c.handlers = nil
	c.Params = make(Params, 0)

	n, params := e.root.search(parts, make(Params, 0))

	if n != nil {
		handlers, ok := n.handlers[r.Method]
		if ok {
			c.Params = params
			c.handlers = handlers
			c.Next()
		} else {
			c.Writer.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
	e.pool.Put(c)
}

func (group *RouterGroup) Group(prefix string) *RouterGroup {
	return &RouterGroup{
		prefix:      group.prefix + prefix,
		engine:      group.engine,
		middlewares: group.middlewares,
	}
}

func (group *RouterGroup) Use(middlewares ...HandlerFunc) {
	group.middlewares = append(group.middlewares, middlewares...)
}

func (group *RouterGroup) addRoute(method string, comp string, handler HandlerFunc) {
	path := group.prefix + comp
	parts := parsePath(path)
	allHandlers := append(group.middlewares, handler)
	group.engine.root.insert(path, parts, method, allHandlers)
}

func (group *RouterGroup) GET(path string, handler HandlerFunc) {
	group.addRoute("GET", path, handler)
}

func (group *RouterGroup) POST(path string, handler HandlerFunc) {
	group.addRoute("POST", path, handler)
}

func (group *RouterGroup) PUT(path string, handler HandlerFunc) {
	group.addRoute("PUT", path, handler)
}

func (group *RouterGroup) DELETE(path string, handler HandlerFunc) {
	group.addRoute("DELETE", path, handler)
}

func (group *RouterGroup) PATCH(path string, handler HandlerFunc) {
	group.addRoute("PATCH", path, handler)
}

func parsePath(path string) []string {
	vs := strings.Split(path, "/")
	parts := make([]string, 0)
	for _, item := range vs {
		if item != "" {
			parts = append(parts, item)
			if item[0] == ':' || item[0] == '*' {
				break
			}
		}
	}
	return parts
}
