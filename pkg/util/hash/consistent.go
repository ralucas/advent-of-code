package hash

import (
	"fmt"
	"hash"
	"hash/fnv"
)

type Server struct {
	id   string
	hash hash.Hash64
}

type ConsistentHasher struct {
	servers []Server
}

func NewConsistentHasher(servers []string) (*ConsistentHasher, error) {
	ss := make([]Server, len(servers))
	for _, srv := range servers {
		h := fnv.New64a()

		_, err := h.Write([]byte(srv))
		if err != nil {
			return nil, fmt.Errorf("failed to hash server [%s]: %w", srv, err)
		}

		ss = append(ss, Server{id: srv, hash: h})
	}

	return &ConsistentHasher{
		servers: ss,
	}, nil
}

func (c *ConsistentHasher) Assign(key string) (Server, error) {
	keyHash := fnv.New64a()

	_, err := keyHash.Write([]byte(key))
	if err != nil {
		return Server{}, err
	}

	minDist := struct {
		server Server
		dist   uint64
	}{}
	for _, srv := range c.servers {
		if srv.hash.Sum64() > keyHash.Sum64() {
			dist := srv.hash.Sum64() - keyHash.Sum64()
			if dist < minDist.dist {
				minDist.server = srv
				minDist.dist = dist
			}
		}
	}

	return minDist.server, nil
}

func (c *ConsistentHasher) AddServer(id string) error {
	h := fnv.New64a()

	_, err := h.Write([]byte(id))
	if err != nil {
		return err
	}

	srv := Server{id: id, hash: h}
	c.servers = append(c.servers, srv)

	return c.rebalance()
}

func (c *ConsistentHasher) RemoveServer(id string) error {
	return nil
}

func (c *ConsistentHasher) rebalance() error {
	return nil
}
